package main

import "os"

func readCredentialBytes(path string) ([]byte, error)  { return os.ReadFile(path) }
func saveCredentials(path string, c credentials) error { return privateJSON(path, c) }
