package handlers

type ProxyRequest struct {
	IDInstance       string `json:"idInstance"`
	ApiTokenInstance string `json:"apiTokenInstance"`
	MethodName       string `json:"methodName"`
	ChatID           string `json:"chatId"`
	Message          string `json:"message"`
	FileURL          string `json:"fileUrl"`
}

type SendMessagePayload struct {
	ChatID  string `json:"chatId"`
	Message string `json:"message"`
}

type SendFilePayload struct {
	ChatID   string `json:"chatId"`
	FileURL  string `json:"urlFile"`
	FileName string `json:"fileName"`
}

type Response struct {
	Data  interface{} `json:"data"`
	Error string      `json:"error"`
}
