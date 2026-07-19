package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/yaroslavlikh/code-agent/backend/pkg/client"
	"github.com/yaroslavlikh/code-agent/backend/pkg/logger"
)

// Service содержит бизнес-логику бэкенда, координируя работу с очередью, клиентом оркестратора и механизмом обновления результатов.
type Service struct {
	log     *logger.Logger
	Client  *client.Client
	queue   QueueManager
	updater Updater
}

func NewService(client *client.Client, queue QueueManager, logger *logger.Logger) *Service {
	return &Service{
		Client:  client,
		log:     logger,
		queue:   queue,
		updater: NewJsonUpdater("result/"),
	}
}

func (s *Service) ProcessQuestion(ctx context.Context, message, workspaceRoot, selectedFile string, metadata map[string]string) (string, error) {
	req_id, err := s.queue.Add()
	if err != nil {
		return "", err
	}
	go func() {
		status, err := s.Client.CallOrchestrator(ctx,
			req_id, message, workspaceRoot, selectedFile, metadata)
		if err != nil {
			if ctx.Err() == nil {
				s.log.Error().Err(err).Msg("Failed to call orchestrator")
			}
		}

		s.queue.Set(req_id, status)
	}()

	return req_id, nil
}

func (s *Service) ResultQuestion(request_id string) (*UpdateResponce, error) {
	status, err := s.queue.Check(request_id)
	if err != nil {
		return nil, err
	}
	if status != "waiting_confirmation" {
		return nil, errors.New("request is not waiting confirmation")
	}

	res, err := s.updater.Get(request_id)
	if err != nil {
		return nil, err
	}

	return res, nil
}

func (s *Service) ProcessUpdate(req_id string, req *UpdateRequest) error {
	_, err := s.queue.Check(req_id)
	if err != nil {
		return err
	}

	err = s.queue.Set(req_id, "waiting_confirmation")
	if err != nil {
		return err
	}

	err = s.updater.Add(req_id, &UpdateResponce{
		Request_id:   req.Request_id,
		Status:       "waiting_confirmation",
		Preview_type: req.Action,
		Path:         req.Path,
		Old_content:  req.Old_content,
		New_content:  req.New_content,
		Message:      "-",
	})
	if err != nil {
		return err
	}

	return nil
}

func (s *Service) ConfirmResult(responce *ResultConfirmResponce) error {
	_, err := s.queue.Check(responce.Request_id)
	if err != nil {
		return err
	}
	switch responce.Status {
	case "approve":
		return nil
	case "reject":

		return nil
	default:
		return fmt.Errorf("Unknown status: %s", responce.Status)
	}
}
