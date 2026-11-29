package steamworkshop

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
)

// Refresh published files and return an array of id for updated files
func RefreshPublishedFiles(ctx context.Context, db *sql.DB, apiKey string, appId uint, full bool, opts ...QueryFilesOption) ([]string, error) {
	log.Println("Starting files refresh")

	cursor := "*"
	page := 1

	publishedfiles := []string{}

	for {
		log.Println("QueryFiles cursor "+cursor+" page", page)
		content, err := QueryFiles(apiKey, appId, cursor, opts...)
		if err != nil {
			return nil, fmt.Errorf("error in RefreshPublishedFiles: <%w>", err)
		}

		response, ok := content["response"].(map[string]any)
		if !ok {
			return nil, errors.New("missing response key in api response")
		}

		next, ok := response["next_cursor"].(string)
		if !ok {
			return nil, errors.New("next_cursor is missing or don't have an expected format")
		}

		if next == cursor {
			// Pagination end
			break
		}

		files, ok := response["publishedfiledetails"].([]any)
		if !ok {
			return nil, errors.New("publishedfiledetails don't have an expected format")
		}

		anyUpdated := false
		for _, f := range files {
			file, ok := f.(map[string]any)
			if !ok {
				return nil, errors.New("publishedfiledetails don't have an expected format")
			}
			result, ok := file["result"].(float64)
			if !ok {
				return nil, errors.New("publishedfiledetails don't have an expected format for key result")
			}
			if result != 1 {
				return nil, errors.New("publishedfiledetails result is not 1")
			}

			publishedfileid, updated, err := insertPublishedFile(db, file)
			if err != nil {
				log.Println("failed to insert file: ", err)
			}

			if updated {
				publishedfiles = append(publishedfiles, publishedfileid)
			}

			if updated {
				anyUpdated = true
			}
		}

		if !full && !anyUpdated {
			log.Println("no file updated on the entire page, leaving")
			break
		}

		page++
		cursor = next

		// Check context cancelation
		if ctx.Err() != nil {
			return publishedfiles, nil
		}
	}

	return publishedfiles, nil
}
