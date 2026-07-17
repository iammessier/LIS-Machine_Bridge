package storage

import "os"

func SaveBMP(filename string, data []byte) error {
	return os.WriteFile(filename, data, 0644)
}
