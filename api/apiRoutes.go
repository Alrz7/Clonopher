package api

import (
	"clonopher/ext"
	"clonopher/internal"
	"clonopher/mcp"
	"io/fs"
	"net/http"
	"strings"

	"github.com/julienschmidt/httprouter"
)

func (api *ApiConfig) routes() (*httprouter.Router, error) {
	router := httprouter.New()

	webFS, err := fs.Sub(ext.WebFs, "client/dist")
	if err != nil {
		return nil, err
	}

	router.NotFound = spaHandler(webFS)

	router.GET("/", func(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
		spaHandler(webFS).ServeHTTP(w, r)
	})

	// Payload monitoring
	router.HandlerFunc(http.MethodGet, "/api/v1/payloads/stats", api.HandleGetPayloadStats)
	router.HandlerFunc(http.MethodGet, "/api/v1/logs", api.HandleGetGlobalLogs)
	router.HandlerFunc(http.MethodGet, "/api/v1/stagings", api.HandleGetStagingFiles)

	// Directory browsing
	router.HandlerFunc(http.MethodGet, "/api/v1/directories/list", api.HandleGetDirList)
	router.HandlerFunc(http.MethodPost, "/api/v1/directories/query", api.HandleGetGlobalDirectory)
	router.HandlerFunc(http.MethodPost, "/api/v1/directories/info", api.HandleGetDirInfo)

	// Payload submission
	router.HandlerFunc(http.MethodPost, "/api/v1/payloads/new", api.HandleProcessFiles)
	router.HandlerFunc(http.MethodPost, "/api/v1/payloads/text", api.HandleProcessTextFile)
	router.HandlerFunc(http.MethodPost, "/api/v1/payloads/file", api.HandleUploadFile)
	router.HandlerFunc(http.MethodDelete, "/api/v1/payloads/file", api.HandleDeleteStaging)

	// MCP Routing
	mcpHandler := mcp.Setup()

	router.Handler(http.MethodPost, "/mcp", mcpHandler)
	router.Handler(http.MethodGet, "/mcp", mcpHandler)
	router.Handler(http.MethodDelete, "/mcp", mcpHandler)

	return router, nil
}

func spaHandler(fsys fs.FS) http.Handler {
	fileServer := http.FileServer(http.FS(fsys))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/")

		if path != "" {
			if _, err := fs.Stat(fsys, path); err == nil {
				fileServer.ServeHTTP(w, r)
				return
			}
		}

		http.ServeFileFS(w, r, fsys, "index.html")
	})
}

func (api *ApiConfig) HealthStatus(w http.ResponseWriter, r *http.Request) {
	stat := internal.Envelope{
		"status": "available",
	}
	err := api.writeJSON(w, http.StatusOK, stat, nil)
	if err != nil {
		api.serverErrorResponse(w, r, err)
	}
}
