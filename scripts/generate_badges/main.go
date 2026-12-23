package main

import (
	"fmt"
	"os"
	"strings"
)

// BadgeConfig configuración de badges
type BadgeConfig struct {
	Label      string
	Message    string
	Color      string
	Style      string
	Logo       string
	LabelColor string
}

func main() {
	badges := []BadgeConfig{
		{
			Label:   "GitHub Stars",
			Message: "stars",
			Color:   "brightgreen",
			Style:   "flat-square",
		},
		{
			Label:   "Downloads",
			Message: "downloads",
			Color:   "blue",
			Style:   "flat-square",
		},
		{
			Label:   "License",
			Message: "MIT",
			Color:   "blue",
			Style:   "flat-square",
		},
		{
			Label:   "Go Version",
			Message: "go",
			Color:   "00ADD8",
			Style:   "flat-square",
			Logo:    "go",
		},
		{
			Label:   "Build",
			Message: "build",
			Color:   "brightgreen",
			Style:   "flat-square",
		},
		{
			Label:   "Release",
			Message: "release",
			Color:   "green",
			Style:   "flat-square",
		},
		{
			Label:   "Code Quality",
			Message: "quality",
			Color:   "brightgreen",
			Style:   "flat-square",
		},
		{
			Label:   "Security",
			Message: "security",
			Color:   "brightgreen",
			Style:   "flat-square",
		},
	}

	// Generar badges para README
	generateReadmeBadges(badges)

	// Generar badges markdown
	generateMarkdownBadges(badges)

	fmt.Println("✅ Badges generated successfully!")
	fmt.Println("📝 Check scripts/badges/ for generated files")
}

func generateReadmeBadges(badges []BadgeConfig) {
	os.MkdirAll("scripts/badges", 0755)

	var sb strings.Builder
	sb.WriteString("# GhostCLI Badges\n\n")
	sb.WriteString("Copy these badges to your README.md:\n\n")

	for _, badge := range badges {
		url := generateBadgeURL(badge)
		sb.WriteString(fmt.Sprintf("%s\n", url))
	}

	os.WriteFile("scripts/badges/README.md", []byte(sb.String()), 0644)
}

func generateMarkdownBadges(badges []BadgeConfig) {
	var sb strings.Builder
	sb.WriteString("# GhostCLI README Badges\n\n")
	sb.WriteString("## Badges Section for README.md\n\n")
	sb.WriteString("```markdown\n")

	for _, badge := range badges {
		url := generateBadgeURL(badge)
		sb.WriteString(fmt.Sprintf("%s  \n", url))
	}

	sb.WriteString("```\n\n")
	sb.WriteString("## Individual Badges\n\n")

	for _, badge := range badges {
		url := generateBadgeURL(badge)
		sb.WriteString(fmt.Sprintf("### %s\n\n", badge.Label))
		sb.WriteString(fmt.Sprintf("```\n%s\n```\n\n", url))
	}

	os.WriteFile("scripts/badges/badges.md", []byte(sb.String()), 0644)
}

func generateBadgeURL(config BadgeConfig) string {
	baseURL := "https://img.shields.io/badge"

	url := fmt.Sprintf("%s/%s-%s-%s", baseURL,
		sanitize(config.Label),
		sanitize(config.Message),
		config.Color)

	if config.Style != "" {
		url += "?style=" + config.Style
	}

	if config.Logo != "" {
		if strings.Contains(url, "?") {
			url += "&logo=" + config.Logo
		} else {
			url += "?logo=" + config.Logo
		}
	}

	return fmt.Sprintf("![%s](%s)", config.Label, url)
}

func sanitize(s string) string {
	// Reemplazar espacios con guiones
	return strings.ReplaceAll(s, " ", "_")
}

// generateCustomBadge genera un badge personalizado
func generateCustomBadge(label, message, color string) string {
	config := BadgeConfig{
		Label:   label,
		Message: message,
		Color:   color,
		Style:   "flat-square",
	}
	return generateBadgeURL(config)
}

// generateDynamicBadge genera un badge con datos dinámicos
func generateDynamicBadge(repo string, metric string) string {
	// Usar shields.io para métricas dinámicas de GitHub
	return fmt.Sprintf("![%s](https://img.shields.io/github/%s/%s?style=flat-square)",
		metric, metric, repo)
}
