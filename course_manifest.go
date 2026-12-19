package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/kataras/golog"
	"github.com/smallnest/notex/backend"
)

// CourseManifest describes a course whose sources can be imported into one
// notebook per module. Empty source lists are allowed for modules whose Moodle
// materials still need to be exported manually.
type CourseManifest struct {
	ID              string         `json:"id"`
	Title           string         `json:"title"`
	Language        string         `json:"language"`
	CourseURL       string         `json:"course_url"`
	SourceNote      string         `json:"source_note"`
	Transformations []string       `json:"transformations"`
	Modules         []CourseModule `json:"modules"`
}

type CourseModule struct {
	ID               string         `json:"id"`
	Title            string         `json:"title"`
	MoodleSectionURL string         `json:"moodle_section_url"`
	Sources          []CourseSource `json:"sources"`
}

type CourseSource struct {
	Name string `json:"name"`
	Type string `json:"type"`
	URL  string `json:"url"`
	Note string `json:"note"`
}

func runCourseManifestMode(ctx context.Context, cfg backend.Config, manifestPath, notebookPrefix string) {
	manifest, err := loadCourseManifest(manifestPath)
	if err != nil {
		golog.Fatalf("failed to load course manifest: %v", err)
	}

	if manifest.Title == "" {
		golog.Fatalf("course manifest is missing a title")
	}
	if len(manifest.Modules) == 0 {
		golog.Fatalf("course manifest contains no modules")
	}

	vectorStore, err := backend.NewVectorStore(cfg)
	if err != nil {
		golog.Fatalf("failed to initialize vector store: %v", err)
	}
	store, err := backend.NewStore(cfg)
	if err != nil {
		golog.Fatalf("failed to initialize store: %v", err)
	}

	if notebookPrefix == "" {
		notebookPrefix = manifest.Title
	}

	created := 0
	failed := 0
	for _, module := range manifest.Modules {
		if len(module.Sources) == 0 {
			golog.Infof("⏭️  skipping module %s (%s): no sources configured", module.ID, module.Title)
			continue
		}

		notebookTitle := fmt.Sprintf("%s · Módulo %s: %s", notebookPrefix, module.ID, module.Title)
		notebook, err := store.CreateNotebook(ctx, "", notebookTitle, manifest.CourseURL, map[string]interface{}{
			"course_manifest": manifest.ID,
			"module_id":       module.ID,
			"module_title":    module.Title,
			"language":        manifest.Language,
		})
		if err != nil {
			golog.Errorf("failed to create notebook for module %s: %v", module.ID, err)
			failed++
			continue
		}

		for _, courseSource := range module.Sources {
			if strings.TrimSpace(courseSource.URL) == "" {
				golog.Errorf("module %s source %q has no URL", module.ID, courseSource.Name)
				failed++
				continue
			}

			golog.Infof("🎧 importing module %s source: %s", module.ID, courseSource.Name)
			content, err := vectorStore.ExtractFromURL(ctx, courseSource.URL)
			if err != nil {
				golog.Errorf("failed to extract %s: %v", courseSource.URL, err)
				failed++
				continue
			}

			sourceType := courseSource.Type
			if sourceType == "" {
				sourceType = "url"
			}
			source := &backend.Source{
				NotebookID: notebook.ID,
				Name:       courseSource.Name,
				Type:       sourceType,
				URL:        courseSource.URL,
				Content:    content,
				Metadata: map[string]interface{}{
					"course_manifest": manifest.ID,
					"module_id":       module.ID,
					"module_title":    module.Title,
					"source_note":     courseSource.Note,
				},
			}
			if err := store.CreateSource(ctx, source); err != nil {
				golog.Errorf("failed to create source %s: %v", courseSource.Name, err)
				failed++
				continue
			}

			if _, err := vectorStore.IngestText(ctx, notebook.ID, source.Name, content); err != nil {
				golog.Errorf("failed to index source %s: %v", courseSource.Name, err)
				failed++
				continue
			}
		}
		created++
		golog.Infof("✅ module notebook ready: %s (%s)", notebookTitle, notebook.ID)
	}

	fmt.Printf("\nCourse import complete: %d module notebooks created, %d source/module errors.\n", created, failed)
}

func loadCourseManifest(path string) (*CourseManifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var manifest CourseManifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}
	return &manifest, nil
}
