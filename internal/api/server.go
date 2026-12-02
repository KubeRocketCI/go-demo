package api

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/KubeRocketCI/go-demo/internal/models"
)

const helloMessage = "Hello, World!"

var _ StrictServerInterface = (*Server)(nil)

// Server implements StrictServerInterface.
type Server struct{}

// NewServer creates a new Server instance.
func NewServer() *Server {
	return &Server{}
}

// GetHello implements StrictServerInterface.
func (s *Server) GetHello(_ context.Context, _ GetHelloRequestObject) (GetHelloResponseObject, error) {
	return GetHello200JSONResponse(models.HelloResponse{Message: helloMessage}), nil
}

// BuildHandler returns the API handler.
func BuildHandler() ServerInterface {
	return NewStrictHandler(NewServer(), nil)
}

// NewHTTPHandler mounts si on r.
func NewHTTPHandler(si ServerInterface, r chi.Router) http.Handler {
	return HandlerWithOptions(si, ChiServerOptions{
		BaseRouter: r,
	})
}
