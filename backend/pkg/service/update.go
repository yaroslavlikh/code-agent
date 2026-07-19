package service

import (
	"encoding/json"
	"fmt"
	"os"
)

// Updater определяет интерфейс для сохранения и получения результатов обработки запросов.
type Updater interface {
	Add(req_id string, req *UpdateResponce) error
	Get(req_id string) (*UpdateResponce, error)
}

// JsonUpdater реализует интерфейс Updater, сохраняя результаты в виде JSON-файлов на диске.
type JsonUpdater struct {
	basePath string
}

func NewJsonUpdater(basePath string) *JsonUpdater {
	return &JsonUpdater{
		basePath: basePath,
	}
}

func (u *JsonUpdater) Add(req_id string, req *UpdateResponce) error {
	file, err := os.Create(fmt.Sprintf("%s%s.json", u.basePath, req_id))
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	err = encoder.Encode(req)
	if err != nil {
		return err
	}

	return nil
}

func (u *JsonUpdater) Get(req_id string) (*UpdateResponce, error) {
	file, err := os.Open(fmt.Sprintf("%s%s.json", u.basePath, req_id))
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var res UpdateResponce
	encoder := json.NewDecoder(file)
	err = encoder.Decode(&res)
	if err != nil {
		return nil, err
	}

	return &res, nil
}
