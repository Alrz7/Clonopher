package api

import (
	"clonopher/app/burrow"
	"clonopher/app/core"
	"clonopher/internal"
	"clonopher/internal/loggy"
	"maps"
	"net/http"
	"slices"
)

func (api *ApiConfig) HandleGetPayloadStats(w http.ResponseWriter, r *http.Request) {
	res := internal.Envelope{}

	snapShot := map[string]core.Status{}

	core.PDB.Mu.RLock()
	for id, payload := range core.PDB.All {
		payload.Status.Mu.RLock()
		status := *payload.Status
		payload.Status.Mu.RUnlock()

		for _, st := range status.Road {
			status.RoadStr = append(status.RoadStr, st.Path)
		}
		status.Path = status.Directory.Path
		status.Directory = nil
		status.Road = nil
		snapShot[id] = status
	}
	core.PDB.Mu.RUnlock()

	res["payloads"] = snapShot

	err := api.writeJSON(w, http.StatusOK, res, nil)
	if err != nil {
		api.serverErrorResponse(w, r, err)
		return
	}
}

func (api *ApiConfig) HandleGetGlobalLogs(w http.ResponseWriter, r *http.Request) {
	res := internal.Envelope{}
	GlbLogs := loggy.GetAll()
	res["logs"] = GlbLogs

	err := api.writeJSON(w, http.StatusOK, res, nil)
	if err != nil {
		api.serverErrorResponse(w, r, err)
		return
	}
}

func (api *ApiConfig) HandleGetDirList(w http.ResponseWriter, r *http.Request) {
	res := internal.Envelope{}

	burrow.GlbsMu.RLock()
	list := slices.Collect(maps.Keys(burrow.Globals))
	burrow.GlbsMu.RUnlock()
	slices.Sort(list)
	res["list"] = list

	err := api.writeJSON(w, http.StatusOK, res, nil)
	if err != nil {
		api.serverErrorResponse(w, r, err)
		return
	}
}

func (api *ApiConfig) HandleGetGlobalDirectory(w http.ResponseWriter, r *http.Request) {
	var entry struct {
		Title string `json:"select"`
	}
	err := api.readJson(w, r, &entry)
	if err != nil {
		api.badRequestResponse(w, r, err)
		return
	}
	res := internal.Envelope{}

	slected, found := burrow.GetFromGlobals(entry.Title)
	if !found {
		api.badRequestResponse(w, r, loggy.Sayf("Option %v was not found in Global Map!", entry.Title))
		return
	}
	snapShot := slected.SnapShot(10) // negative depth means unlimited shots
	res["selected"] = snapShot

	err = api.writeJSON(w, http.StatusOK, res, nil)
	if err != nil {
		api.serverErrorResponse(w, r, err)
		return
	}
}

func (api *ApiConfig) HandleGetDirInfo(w http.ResponseWriter, r *http.Request) {
	var entry struct {
		Path string `json:"path"`
	}
	err := api.readJson(w, r, &entry)
	if err != nil {
		api.badRequestResponse(w, r, err)
		return
	}
	res := internal.Envelope{}

	dir, ok := burrow.GetFromAll(entry.Path)
	if !ok {
		res["info"] = nil
		err := api.writeJSON(w, http.StatusOK, res, nil)
		if err != nil {
			api.serverErrorResponse(w, r, err)
			return
		}
		return
	}

	dir.Mu.RLock()
	if dir.Info != nil {
		res["info"] = *dir.Info
	} else {
		res["info"] = nil
	}
	dir.Mu.RUnlock()

	err = api.writeJSON(w, http.StatusOK, res, nil)
	if err != nil {
		api.serverErrorResponse(w, r, err)
		return
	}
}

func (api *ApiConfig) HandleGetStagingFiles(w http.ResponseWriter, r *http.Request) {
	res := internal.Envelope{}

	stagings := burrow.GlobalStagings.GetIdleStagings()
	res["stagings"] = stagings

	err := api.writeJSON(w, http.StatusOK, res, nil)
	if err != nil {
		api.serverErrorResponse(w, r, err)
		return
	}
}

func (api *ApiConfig) HandleDeleteStaging(w http.ResponseWriter, r *http.Request) {
	var entry struct {
		ID string `json:"id"`
	}
	err := api.readJson(w, r, &entry)
	if err != nil {
		api.badRequestResponse(w, r, err)
		return
	}

	err = api.writeJSON(w, http.StatusAccepted, internal.Envelope{"message": "Deleting Asset..."}, nil)
	if err != nil {
		api.serverErrorResponse(w, r, err)
		return
	}

	go func() {
		err = burrow.GlobalStagings.DeleteById(entry.ID)
		if err != nil {
			loggy.AddNewr(loggy.PdLError, "There was an error while deleting Asset", err)
			return
		}
	}()
}
