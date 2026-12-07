package main

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

type credentials struct {
	Token        string        `json:"clientToken"`
	Key          string        `json:"providerKey,omitempty"`
	CustomModels []customModel `json:"customModels,omitempty"`
}
type store struct {
	mu         sync.RWMutex
	dir        string
	value      credentials
	prefs      map[string]string
	aliases    map[string]string
	generation uint64
	records    map[string]requestRecord
}

func randomToken() string {
	b := make([]byte, 32)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func privateJSON(path string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".pending-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(append(data, '\n')); err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}

func loadStore(dir string, create bool) (*store, error) {
	s := &store{dir: dir}
	path := filepath.Join(dir, "credentials.json")
	data, err := readCredentialBytes(path)
	if errors.Is(err, os.ErrNotExist) && create {
		s.value.Token = randomToken()
		err = saveCredentials(path, s.value)
	} else if err == nil {
		err = json.Unmarshal(data, &s.value)
		if err == nil && len(s.value.Token) < 32 {
			err = fmt.Errorf("本地凭据文件不完整")
		}
	}
	if err == nil {
		err = s.readPreferences()
	}
	if err == nil {
		s.readDesktopAliases()
	}
	return s, err
}
func (s *store) credPath() string      { return filepath.Join(s.dir, "credentials.json") }
func (s *store) snapshot() credentials { s.mu.RLock(); defer s.mu.RUnlock(); return s.value.clone() }
func (s *store) setKey(key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := s.value.clone()
	next.Key = key
	if err := saveCredentials(s.credPath(), next); err != nil {
		return err
	}
	if s.value.Key != key {
		s.generation++
		s.records = nil
	}
	s.value = next
	return nil
}
