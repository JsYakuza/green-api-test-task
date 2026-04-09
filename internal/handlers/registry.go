package handlers

import (
	"context"
	"path/filepath"
)

type methodExecutor func(ctx context.Context, h *Handler, r ProxyRequest) Response

var methodRegistry = map[string]methodExecutor{
	"getSettings":      execGetSettings,
	"getStateInstance": execGetStateInstance,
	"sendMessage":      execSendMessage,
	"sendFileByUrl":    execSendFile,
}

func (h *Handler) executeRequest(ctx context.Context, r ProxyRequest, payload interface{}) Response {
	data, err := h.Client.Execute(ctx, r.IDInstance, r.ApiTokenInstance, r.MethodName, payload)
	return Response{
		Data:  data,
		Error: formatError(err),
	}
}

func execGetSettings(ctx context.Context, h *Handler, r ProxyRequest) Response {
	if err := validateAuth(r); err != nil {
		return Response{Error: err.Error()}
	}
	return h.executeRequest(ctx, r, nil)
}

func execGetStateInstance(ctx context.Context, h *Handler, r ProxyRequest) Response {
	if err := validateAuth(r); err != nil {
		return Response{Error: err.Error()}
	}
	return h.executeRequest(ctx, r, nil)
}

func execSendMessage(ctx context.Context, h *Handler, r ProxyRequest) Response {
	if err := validateMessage(r); err != nil {
		return Response{Error: err.Error()}
	}
	payload := SendMessagePayload{
		ChatID:  r.ChatID + "@c.us",
		Message: r.Message,
	}
	return h.executeRequest(ctx, r, payload)
}

func execSendFile(ctx context.Context, h *Handler, r ProxyRequest) Response {
	if err := validateFile(r); err != nil {
		return Response{Error: err.Error()}
	}
	payload := SendFilePayload{
		ChatID:   r.ChatID + "@c.us",
		FileURL:  r.FileURL,
		FileName: filepath.Base(r.FileURL),
	}
	return h.executeRequest(ctx, r, payload)
}

func formatError(err error) string {
	if err != nil {
		return err.Error()
	}
	return ""
}
