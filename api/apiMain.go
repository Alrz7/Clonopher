package api

import (
	"clonopher/app/config"
	"clonopher/internal/loggy"
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"
)

type ApiConfig struct {
	Ctx     context.Context
	Close   context.CancelFunc
	Options *config.Config
}

func (api *ApiConfig) Run() error {

	routers, err := api.routes()
	if err != nil {
		return err
	}

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", api.Options.Api.Port),
		Handler:      routers,
		IdleTimeout:  time.Minute,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	// loggy.Info("Starting clonopher on", "url", fmt.Sprintf("http://localhost:%d/", api.Options.Api.Port))

	err = srv.ListenAndServe()

	if errors.Is(err, http.ErrServerClosed) {
		return nil
	} else {
		return loggy.Sayf("There was an error while starting the Api server, err: %v", err.Error())
	}
}
