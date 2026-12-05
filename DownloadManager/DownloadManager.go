package DownloadManager

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type DownloadManager struct {
}

type Download struct {
	Name         string `json:"name"`
	Url          string `json:"url"`
	SaveLocation string `json:"saveLocation"`
}

func getAppdata() string {
	appdata, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return appdata
}

func (dm *DownloadManager) InitFiles() error {
	appdata := getAppdata()
	var ToCreate []string
	ToCreate = []string{
		filepath.Join(appdata, "jadm"),
	}
	for _, f := range ToCreate {
		err := os.MkdirAll(f, 0o755)
		if err != nil {
			return err
		}
	}
	ToCreate = []string{
		filepath.Join(appdata, "jadm", "downloads.json"),
	}
	bytes, err := json.MarshalIndent([]Download{}, "", "  ")
	err = os.WriteFile(ToCreate[0], bytes, 0600)
	if err != nil {
		return err
	}
	return nil
}

func (dm *DownloadManager) NewDownload(request Download) error {
	appdata := getAppdata()
	ListDir := filepath.Join(appdata, "jadm", "downloads.json")
	file, err := os.ReadFile(ListDir)
	if err != nil {
		return err
	}
	var Data []Download
	err = json.Unmarshal(file, &Data)
	if err != nil {
		return err
	}
	Data = append(Data, request)
	bytes, err := json.MarshalIndent(Data, "", "  ")
	err = os.WriteFile(ListDir, bytes, 0600)
	if err != nil {
		return err
	}
	return nil
}
