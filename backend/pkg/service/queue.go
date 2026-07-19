package service

import (
	"encoding/json"
	"fmt"
	"os"
)

// QueueManager определяет интерфейс для управления очередью запросов.
type QueueManager interface {
	Add() (string, error)
	Check(req_id string) (string, error)
	Set(req_id string, status string) error
}

// Queue управляет очередью запросов, отслеживая их статусы и сохраняя состояние в JSON-файл.
type Queue struct {
	Queue_path string
	queue      map[string]string
}

func NewQueue(queue_path string) (*Queue, error) {
	_, err := os.Stat(queue_path)
	if os.IsNotExist(err) {
		//file not exists
		file, err := os.Create(queue_path)
		if err != nil {
			return nil, err
		}
		defer file.Close()
		return &Queue{
			queue:      make(map[string]string, 0),
			Queue_path: queue_path,
		}, nil
	} else if err != nil {
		return nil, err
	}

	file, err := os.Open(queue_path)
	if err != nil {
		return nil, err
	}

	var queue map[string]string
	decoder := json.NewDecoder(file)
	decoder.Decode(&queue)

	if queue == nil {
		queue = make(map[string]string)
	}

	return &Queue{
		queue:      queue,
		Queue_path: queue_path,
	}, nil
}

func (q *Queue) Add() (string, error) {
	l := len(q.queue)
	req_id := fmt.Sprintf("req_%d", l)
	q.queue[req_id] = "processing"
	file, err := os.Create(q.Queue_path)
	if err != nil {
		return "", err
	}
	encoder := json.NewEncoder(file)
	err = encoder.Encode(q.queue)
	if err != nil {
		return "", err
	}

	return req_id, nil
}

func (q *Queue) Check(req_id string) (string, error) {
	status, ok := q.queue[req_id]
	if !ok {
		return "", fmt.Errorf("Not started")
	}
	return status, nil
}

func (q *Queue) Set(req_id string, status string) error {
	_, ok := q.queue[req_id]
	if !ok {
		return fmt.Errorf("Not started")
	}
	q.queue[req_id] = status
	file, err := os.Create(q.Queue_path)
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(file)
	err = encoder.Encode(q.queue)
	if err != nil {
		return err
	}

	return nil
}
