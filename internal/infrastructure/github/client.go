package github

import (
	"archive/zip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type ReleaseDTO struct {
	TagName     string `json:"tag_name"`
	Name        string `json:"name"`
	ZipballURL  string `json:"zipball_url"`
	PublishDate string `json:"published_at"`
}

type Client struct {
	httpClient *http.Client
	owner      string
	repo       string
}

func NewClient(owner, repo string) *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
		},
		owner: owner,
		repo:  repo,
	}
}

// GetReleases get a list of the availables releases of the repo.
func (c *Client) GetReleases(ctx context.Context) ([]ReleaseDTO, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/releases", c.owner, c.repo)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating HTTP request for GitHub: %w", err)
	}

	req.Header.Set("User-Agent", "BienEnd_BackEnd_Creator")
	req.Header.Set("Accept", "application/vnd.github.v3+json")

	res, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error connecting with the GitHub's API: %w", err)
	}

	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub's status code returned is: %d", res.StatusCode)
	}

	var releases []ReleaseDTO
	if err := json.NewDecoder(res.Body).Decode(&releases); err != nil {
		return nil, fmt.Errorf("error decoding the releases. Error: %w", err)
	}

	return releases, nil
}

func (c *Client) DownloadAndExtractRepo(ctx context.Context, zipballURL string) (string, error) {

	req, err := http.NewRequestWithContext(ctx, "GET", zipballURL, nil)
	if err != nil {
		return "", fmt.Errorf("error creating the request to download the repo: %w", err)
	}

	req.Header.Set("User-Agent", "BienEnd_BackEnd_Creator")

	res, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("error downloading the repo: %s", err)
	}

	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download failed wiht the code: %d", res.StatusCode)
	}

	tmpFile, err := os.CreateTemp("", "bienend-repo-*.zip")
	if err != nil {
		return "", fmt.Errorf("error creating the temporal ZIP file: %w", err)
	}

	defer os.Remove(tmpFile.Name())
	defer tmpFile.Close()

	_, err = io.Copy(tmpFile, res.Body)
	if err != nil {
		return "", fmt.Errorf("error writting data in temporal file: %w", err)
	}

	extractDir, err := os.MkdirTemp("", "bienend-extracted-*")
	if err != nil {
		return "", fmt.Errorf("error creating extraction directory: %w", err)
	}

	if err := unzipSource(tmpFile.Name(), extractDir); err != nil {
		os.RemoveAll(extractDir)
		return "", fmt.Errorf("error unziping the repo: %w", err)
	}

	return extractDir, nil
}

func unzipSource(zipFile, destDir string) error {
	reader, err := zip.OpenReader(zipFile)
	if err != nil {
		return err
	}

	defer reader.Close()

	for _, file := range reader.File {
		fpath := filepath.Join(destDir, file.Name)
		if !strings.HasPrefix(fpath, filepath.Clean(destDir)+string(os.PathSeparator)) {
			return fmt.Errorf("illegal path in the zip: %s", file.Name)
		}

		if file.FileInfo().IsDir() {
			os.MkdirAll(fpath, os.ModePerm)
			continue
		}

		if err := os.MkdirAll(filepath.Dir(fpath), os.ModePerm); err != nil {
			return err
		}

		outFile, err := os.OpenFile(fpath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, file.Mode())
		if err != nil {
			return err
		}

		rc, err := file.Open()
		if err != nil {
			outFile.Close()
			return err
		}

		_, err = io.Copy(outFile, rc)
		outFile.Close()
		rc.Close()

		if err != nil {
			return err
		}
	}

	return nil
}
