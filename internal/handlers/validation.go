package handlers

import (
	"fmt"
	"net/url"
	"regexp"
)

var phoneRegex = regexp.MustCompile(`^\d{10,15}$`)

func validateAuth(r ProxyRequest) error {
	if r.IDInstance == "" {
		return fmt.Errorf("idInstance is required")
	}
	if r.ApiTokenInstance == "" {
		return fmt.Errorf("apiTokenInstance is required")
	}
	return nil
}

func validateMessage(r ProxyRequest) error {
	if err := validateAuth(r); err != nil {
		return err
	}
	if err := validateChatID(r.ChatID); err != nil {
		return err
	}
	if r.Message == "" {
		return fmt.Errorf("message content cannot be empty")
	}
	return nil
}

func validateFile(r ProxyRequest) error {
	if err := validateAuth(r); err != nil {
		return err
	}
	if err := validateChatID(r.ChatID); err != nil {
		return err
	}
	return validateURL(r.FileURL)
}

func validateChatID(chatID string) error {
	if !phoneRegex.MatchString(chatID) {
		return fmt.Errorf("invalid chatId: must be 10-15 digits")
	}
	return nil
}

func validateURL(rawURL string) error {
	u, err := url.ParseRequestURI(rawURL)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return fmt.Errorf("invalid file URL")
	}
	return nil
}
