package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	//"path/filepath"
	//"strings"

	"github.com/0chain/gosdk/zboxcore/fileref"
	"github.com/0chain/gosdk/zboxcore/sdk"
)

type DownloadRequest struct {
	AllocationID string `json:"allocation_id"`
	FileName     string `json:"filename"`
	AuthTicket   string `json:"auth_ticket"`
	LocalPath    string `json:"local_path"`
}

func DownloadFileHandler(w http.ResponseWriter, r *http.Request) {
	var req DownloadRequest

	// Decode the incoming JSON payload
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		log.Printf("Invalid request payload: %v", err)
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}
	log.Printf("Received download request: %+v", req)

	allocation, err := sdk.GetAllocation(req.AllocationID)
	if err != nil {
		http.Error(w, "Failed to get allocation", http.StatusInternalServerError)
		return
	}

	// Generate the remote path using the file name
	remotePath := "/" + req.FileName
	log.Printf("Generated remote path: %s", remotePath)

	remoteLookupHash := fileref.GetReferenceLookup(req.AllocationID, remotePath)
	log.Printf("Generated remoteLookupHash: %s", remoteLookupHash)

	// Create in-memory file
	//memFile := NewMemFile(remotePath)

	// Download file from Züs
	err = allocation.DownloadFromAuthTicket(
		req.LocalPath, req.AuthTicket, remoteLookupHash, remotePath, false, nil, true,
	)
	if err != nil {
		http.Error(w, "File download failed", http.StatusInternalServerError)
		return
	}
	/*
		err = allocation.DownloadFileToFileHandlerFromAuthTicket(
			memFile, req.AuthTicket, remoteLookupHash, remotePath, false, nil, true,
		)
		if err != nil {
			http.Error(w, "File download failed", http.StatusInternalServerError)
			return
		}
	*/

	/*
		// Detect file extension to set correct Content-Type
		contentType := getContentType(req.FileName)
		w.Header().Set("Content-Type", contentType)
		w.Header().Set("Content-Disposition", "inline; filename="+req.FileName)

		// Send file content to the response
		w.Write(memFile.ToBytes())
	*/
}

/*
// Determine the Content-Type based on file extension
func getContentType(fileName string) string {
	ext := strings.ToLower(filepath.Ext(fileName))
	switch ext {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".gif":
		return "image/gif"
	case ".webp":
		return "image/webp"
	case ".mp4":
		return "video/mp4"
	default:
		return "application/octet-stream"
	}
}
*/
