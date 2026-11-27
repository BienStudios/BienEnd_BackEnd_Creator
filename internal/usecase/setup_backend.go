package usecase

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/BienStudios/BienEnd_BackEnd_Creator/internal/infrastructure/github"
	"github.com/BienStudios/BienEnd_BackEnd_Creator/internal/infrastructure/parser"
	"github.com/BienStudios/BienEnd_BackEnd_Creator/internal/mediator"
)

type SetupBackendUseCase struct {
	githubClient *github.Client
	mediator     *mediator.Mediator
}

func NewSetupBackendUseCase(ghClient *github.Client, m *mediator.Mediator) *SetupBackendUseCase {
	return &SetupBackendUseCase{
		githubClient: ghClient,
		mediator:     m,
	}
}

type SelectReleaseEvent struct {
	zipballURL string
}

type ConfigLoadedEvent struct {
	Config      *parser.EnvConfig
	TempDirPath string
}

func (uc *SetupBackendUseCase) RegisterHandlers() {
	mediator.Register(uc.mediator, func(ctx context.Context, event SelectReleaseEvent) error {
		extractDir, err := uc.githubClient.DownloadAndExtractRepo(ctx, event.zipballURL)
		if err != nil {
			return fmt.Errorf("Download fails: %w", err)
		}

		envExamplePath, err := locateEnvExample(extractDir)
		if err != nil {
			os.RemoveAll(extractDir)
			return fmt.Errorf("An error ocurres locating the example environment file: %w", err)
		}

		envConfig, err := parser.ParseEnvExample(envExamplePath)
		if err != nil {
			os.RemoveAll(extractDir)
			return fmt.Errorf("Error parsing the example environment file: %w", err)
		}

		return mediator.Publish(ctx, uc.mediator, ConfigLoadedEvent{
			Config:      envConfig,
			TempDirPath: extractDir,
		})
	})
}

func locateEnvExample(rootDir string) (string, error) {
	var envPath string

	err := filepath.WalkDir(rootDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if !d.IsDir() && d.Name() == ".env.example" {
			envPath = path
			return filepath.SkipAll // Stopping search
		}

		return nil
	})
	if err != nil {
		return "", err
	}

	if envPath == "" {
		return "", fmt.Errorf("\".env.example\" not found.")
	}

	return envPath, nil
}
