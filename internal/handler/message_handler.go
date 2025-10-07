package handler

import (
	"encoding/json"
	"net/http"

	"diceus-test/internal/model"
	"diceus-test/internal/service"
)

type MessageHandler struct {
	messageService *service.MessageService
}

func NewMessageHandler(messageService *service.MessageService) *MessageHandler {
	return &MessageHandler{
		messageService: messageService,
	}
}

// @Summary Start automatic message sending
// @Description Start the automatic message sending process
// @Tags messaging
// @Accept json
// @Produce json
// @Success 200 {object} model.ServiceStatus
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/messages/start [post]
func (h *MessageHandler) StartMessageSending(w http.ResponseWriter, r *http.Request) {
	if err := h.messageService.Start(); err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	response := model.ServiceStatus{IsRunning: true}
	h.writeJSONResponse(w, http.StatusOK, response)
}

// @Summary Stop automatic message sending
// @Description Stop the automatic message sending process
// @Tags messaging
// @Accept json
// @Produce json
// @Success 200 {object} model.ServiceStatus
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/messages/stop [post]
func (h *MessageHandler) StopMessageSending(w http.ResponseWriter, r *http.Request) {
	if err := h.messageService.Stop(); err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	response := model.ServiceStatus{IsRunning: false}
	h.writeJSONResponse(w, http.StatusOK, response)
}

// @Summary Get service status
// @Description Get the current status of the message sending service
// @Tags messaging
// @Accept json
// @Produce json
// @Success 200 {object} model.ServiceStatus
// @Router /api/messages/status [get]
func (h *MessageHandler) GetServiceStatus(w http.ResponseWriter, r *http.Request) {
	response := model.ServiceStatus{IsRunning: h.messageService.IsRunning()}
	h.writeJSONResponse(w, http.StatusOK, response)
}

// @Summary Get sent messages
// @Description Retrieve a list of all sent messages
// @Tags messaging
// @Accept json
// @Produce json
// @Success 200 {array} model.SentMessage
// @Failure 500 {object} map[string]string
// @Router /api/messages/sent [get]
func (h *MessageHandler) GetSentMessages(w http.ResponseWriter, r *http.Request) {
	messages, err := h.messageService.GetSentMessages()
	if err != nil {
		h.writeErrorResponse(w, http.StatusInternalServerError, "Failed to retrieve sent messages")
		return
	}

	h.writeJSONResponse(w, http.StatusOK, messages)
}

func (h *MessageHandler) writeJSONResponse(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

func (h *MessageHandler) writeErrorResponse(w http.ResponseWriter, statusCode int, message string) {
	response := map[string]string{"error": message}
	h.writeJSONResponse(w, statusCode, response)
}