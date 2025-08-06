package jira

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

const (
	// BoardTypeScrum represents a scrum board type.
	BoardTypeScrum = "scrum"
	// BoardTypeAll represents all board types.
	BoardTypeAll = ""
)

// BoardResult holds response from /board endpoint.
type BoardResult struct {
	MaxResults int      `json:"maxResults"`
	StartAt    int      `json:"startAt"`
	Total      int      `json:"total"`
	IsLast     bool     `json:"isLast"`
	Boards     []*Board `json:"values"`
}

// Boards gets all boards of a given type in a project.
func (c *Client) Boards(project, boardType string) (*BoardResult, error) {
	var allBoards []*Board
	startAt := 0
	maxResults := 50
	var totalCount int
	
	for {
		path := fmt.Sprintf("/board?project=%s&startAt=%d&maxResults=%d", 
			project, startAt, maxResults)
		if boardType != "" {
			path += fmt.Sprintf("&type=%s", boardType)
		}

		result, err := c.board(path)
		if err != nil {
			return nil, err
		}

		allBoards = append(allBoards, result.Boards...)
		totalCount = result.Total

		if result.IsLast || len(result.Boards) < maxResults {
			break
		}

		startAt += len(result.Boards)
	}
	
	return &BoardResult{
		MaxResults: len(allBoards),
		StartAt:    0,
		Total:      totalCount,
		IsLast:     true,
		Boards:     allBoards,
	}, nil
}

// BoardsPaginated gets a single page of boards.
func (c *Client) BoardsPaginated(project, boardType string, startAt, maxResults int) (*BoardResult, error) {
	path := fmt.Sprintf("/board?project=%s&startAt=%d&maxResults=%d", 
		project, startAt, maxResults)
	if boardType != "" {
		path += fmt.Sprintf("&type=%s", boardType)
	}

	return c.board(path)
}

// BoardSearch fetches boards with the given name in a project.
func (c *Client) BoardSearch(project, name string) (*BoardResult, error) {
	path := fmt.Sprintf("/board?project=%s&name=%s", project, name)

	return c.board(path)
}

func (c *Client) board(path string) (*BoardResult, error) {
	res, err := c.GetV1(context.Background(), path, nil)
	if err != nil {
		return nil, err
	}
	if res == nil {
		return nil, ErrEmptyResponse
	}
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		return nil, formatUnexpectedResponse(res)
	}

	var out BoardResult

	err = json.NewDecoder(res.Body).Decode(&out)

	return &out, err
}
