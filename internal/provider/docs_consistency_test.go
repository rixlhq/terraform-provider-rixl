package provider_test

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/rixlhq/terraform-provider-rixl/internal/provider"
)

var (
	allowedResourceSubcategories = []string{
		"Video & Media",
		"Projects & Content",
		"Custom Domains",
		"Identity & Access Management (IAM)",
		"Organizations & Collaboration",
		"Dashboards & Analytics",
		"Billing & Subscriptions",
	}
	subcategoryPattern  = regexp.MustCompile(`(?m)^subcategory:\s*"([^"]+)"\s*$`)
	markdownLinkPattern = regexp.MustCompile(`\]\(([^)\s]+)\)`)
)

func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("expected go.mod at repo root %s: %v", root, err)
	}
	return root
}

func readFileString(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(data)
}

func assertFileExists(t *testing.T, path, reason string) {
	t.Helper()
	if _, err := os.Stat(path); err != nil {
		t.Errorf("missing %s (%s): %v", path, reason, err)
	}
}

func extractSubcategory(content string) string {
	m := subcategoryPattern.FindStringSubmatch(content)
	if len(m) < 2 {
		return ""
	}
	return m[1]
}

func TestDocsAndExamplesCompleteness(t *testing.T) {
	t.Parallel()
	root := repoRoot(t)
	ctx := context.Background()
	p := provider.New("test")()

	indexContent := readFileString(t, filepath.Join(root, "templates", "index.md.tmpl"))
	readmeContent := readFileString(t, filepath.Join(root, "README.md"))
	apiCoverageContent := readFileString(t, filepath.Join(root, "templates", "guides", "api-coverage.md"))
	importGuideContent := readFileString(t, filepath.Join(root, "templates", "guides", "importing-and-state-management.md"))

	t.Run("resources", func(t *testing.T) {
		t.Parallel()
		for _, factory := range p.Resources(ctx) {
			res := factory()
			var meta resource.MetadataResponse
			res.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: "rixl"}, &meta)
			fullName := meta.TypeName
			shortName := strings.TrimPrefix(fullName, "rixl_")

			t.Run(fullName, func(t *testing.T) {
				t.Parallel()
				tmplPath := filepath.Join(root, "templates", "resources", shortName+".md.tmpl")
				docPath := filepath.Join(root, "docs", "resources", shortName+".md")
				examplePath := filepath.Join(root, "examples", "resources", fullName, "resource.tf")
				importPath := filepath.Join(root, "examples", "resources", fullName, "import.sh")

				assertFileExists(t, tmplPath, "resource doc template")
				assertFileExists(t, docPath, "generated resource doc")
				assertFileExists(t, examplePath, "resource usage example")

				doc := readFileString(t, docPath)
				sub := extractSubcategory(doc)
				if !slices.Contains(allowedResourceSubcategories, sub) {
					t.Errorf("%s: invalid or missing subcategory %q", docPath, sub)
				}
				if !strings.Contains(doc, "## Example Usage") {
					t.Errorf("%s: missing '## Example Usage' section", docPath)
				}
				if !strings.Contains(doc, "## Import") {
					t.Errorf("%s: missing '## Import' section", docPath)
				}

				_, importable := res.(resource.ResourceWithImportState)
				if importable {
					assertFileExists(t, importPath, "import example for resource implementing ImportState")
					if !strings.Contains(doc, "terraform import") {
						t.Errorf("%s: resource implements ImportState but doc has no 'terraform import' example", docPath)
					}
				} else if !strings.Contains(strings.ToLower(doc), "does not currently support `terraform import`") {
					t.Errorf("%s: resource does not implement ImportState; doc must explicitly state that terraform import is not supported", docPath)
				}

				if !strings.Contains(indexContent, "(resources/"+shortName+")") {
					t.Errorf("templates/index.md.tmpl: missing link to resources/%s", shortName)
				}
				if !strings.Contains(readmeContent, "/docs/resources/"+shortName+")") {
					t.Errorf("README.md: missing registry link to /docs/resources/%s", shortName)
				}
				if !strings.Contains(apiCoverageContent, "(../resources/"+shortName+")") {
					t.Errorf("templates/guides/api-coverage.md: missing link to ../resources/%s", shortName)
				}
				if !strings.Contains(importGuideContent, fullName) {
					t.Errorf("templates/guides/importing-and-state-management.md: missing entry for %s", fullName)
				}
			})
		}
	})

	t.Run("data_sources", func(t *testing.T) {
		t.Parallel()
		for _, factory := range p.DataSources(ctx) {
			ds := factory()
			var meta datasource.MetadataResponse
			ds.Metadata(ctx, datasource.MetadataRequest{ProviderTypeName: "rixl"}, &meta)
			fullName := meta.TypeName
			shortName := strings.TrimPrefix(fullName, "rixl_")

			t.Run(fullName, func(t *testing.T) {
				t.Parallel()
				tmplPath := filepath.Join(root, "templates", "data-sources", shortName+".md.tmpl")
				docPath := filepath.Join(root, "docs", "data-sources", shortName+".md")
				examplePath := filepath.Join(root, "examples", "data-sources", fullName, "data-source.tf")

				assertFileExists(t, tmplPath, "data source doc template")
				assertFileExists(t, docPath, "generated data source doc")
				assertFileExists(t, examplePath, "data source usage example")

				doc := readFileString(t, docPath)
				sub := extractSubcategory(doc)
				if !slices.Contains(allowedResourceSubcategories, sub) {
					t.Errorf("%s: invalid or missing subcategory %q", docPath, sub)
				}
				if !strings.Contains(doc, "## Example Usage") {
					t.Errorf("%s: missing '## Example Usage' section", docPath)
				}

				if !strings.Contains(indexContent, "(data-sources/"+shortName+")") {
					t.Errorf("templates/index.md.tmpl: missing link to data-sources/%s", shortName)
				}
				if !strings.Contains(readmeContent, "/docs/data-sources/"+shortName+")") {
					t.Errorf("README.md: missing registry link to /docs/data-sources/%s", shortName)
				}
				if !strings.Contains(apiCoverageContent, "(../data-sources/"+shortName+")") {
					t.Errorf("templates/guides/api-coverage.md: missing link to ../data-sources/%s", shortName)
				}
			})
		}
	})

	t.Run("guides", func(t *testing.T) {
		t.Parallel()
		entries, err := os.ReadDir(filepath.Join(root, "templates", "guides"))
		if err != nil {
			t.Fatalf("read templates/guides: %v", err)
		}
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
				continue
			}
			slug := strings.TrimSuffix(entry.Name(), ".md")
			docPath := filepath.Join(root, "docs", "guides", entry.Name())
			assertFileExists(t, docPath, "generated guide doc")

			guideDoc := readFileString(t, docPath)
			if sub := extractSubcategory(guideDoc); sub != "Guides" {
				t.Errorf("%s: expected subcategory \"Guides\", got %q", docPath, sub)
			}
			if !strings.Contains(indexContent, "(guides/"+slug+")") {
				t.Errorf("templates/index.md.tmpl: missing link to guides/%s", slug)
			}
			if !strings.Contains(readmeContent, "/docs/guides/"+slug+")") {
				t.Errorf("README.md: missing registry link to /docs/guides/%s", slug)
			}
		}
	})

	t.Run("extensionless_registry_links", func(t *testing.T) {
		t.Parallel()
		tmplDir := filepath.Join(root, "templates")
		err := filepath.WalkDir(tmplDir, func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			content := readFileString(t, path)
			var bad []string
			for _, m := range markdownLinkPattern.FindAllStringSubmatch(content, -1) {
				target := m[1]
				if strings.HasPrefix(target, "http://") || strings.HasPrefix(target, "https://") || strings.HasPrefix(target, "#") || strings.HasPrefix(target, "mailto:") {
					continue
				}
				base, _, _ := strings.Cut(target, "#")
				if strings.HasSuffix(base, ".md") {
					bad = append(bad, target)
				}
			}
			if len(bad) > 0 {
				t.Errorf("%s: relative links should omit .md extension for Registry rendering: %v", path, bad)
			}
			return nil
		})
		if err != nil {
			t.Fatalf("walk templates: %v", err)
		}
	})
}
