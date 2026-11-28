package main

import (
	"encoding/json"
	"errors"
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

type protectedCredentials struct {
	Data []byte `json:"dpapi_user_v1"`
}

// Windows DPAPI binds this encrypted blob to the local user's credentials.
func credentialBlob(data []byte, encrypt bool) ([]byte, error) {
	if len(data) == 0 {
		return nil, errors.New("订阅凭据为空")
	}
	in := windows.DataBlob{Size: uint32(len(data)), Data: &data[0]}
	var out windows.DataBlob
	var err error
	if encrypt {
		err = windows.CryptProtectData(&in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out)
	} else {
		err = windows.CryptUnprotectData(&in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out)
	}
	if err != nil {
		return nil, err
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
	return append([]byte(nil), unsafe.Slice(out.Data, out.Size)...), nil
}
func readCredentialBytes(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var c protectedCredentials
	if err = json.Unmarshal(data, &c); err != nil {
		return nil, err
	}
	return credentialBlob(c.Data, false)
}
func saveCredentials(path string, c credentials) error {
	data, err := json.Marshal(c)
	if err != nil {
		return err
	}
	sealed, err := credentialBlob(data, true)
	if err != nil {
		return err
	}
	return privateJSON(path, protectedCredentials{sealed})
}
