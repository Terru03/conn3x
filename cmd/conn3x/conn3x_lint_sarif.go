// Copyright (c) The Conn3x Authors
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"maps"
	"net/url"
	"path/filepath"
	"slices"
	"strings"

	"github.com/opentofu/opentofu/internal/conn3x/lint"
	"github.com/opentofu/opentofu/internal/conn3x/version"
)

type sarifLog struct {
	Schema  string     `json:"$schema"`
	Version string     `json:"version"`
	Runs    []sarifRun `json:"runs"`
}

type sarifRun struct {
	Tool               sarifTool                `json:"tool"`
	OriginalURIBaseIDs map[string]sarifArtifact `json:"originalUriBaseIds"`
	Results            []sarifResult            `json:"results"`
}

type sarifTool struct {
	Driver sarifDriver `json:"driver"`
}

type sarifDriver struct {
	Name           string      `json:"name"`
	Version        string      `json:"version"`
	InformationURI string      `json:"informationUri"`
	Rules          []sarifRule `json:"rules"`
}

type sarifRule struct {
	ID                   string             `json:"id"`
	Name                 string             `json:"name"`
	ShortDescription     sarifText          `json:"shortDescription"`
	DefaultConfiguration sarifConfiguration `json:"defaultConfiguration"`
}

type sarifConfiguration struct {
	Level lint.Severity `json:"level"`
}

type sarifText struct {
	Text string `json:"text"`
}

type sarifResult struct {
	RuleID    string          `json:"ruleId"`
	Level     lint.Severity   `json:"level"`
	Message   sarifText       `json:"message"`
	Locations []sarifLocation `json:"locations"`
}

type sarifLocation struct {
	PhysicalLocation sarifPhysicalLocation `json:"physicalLocation"`
}

type sarifPhysicalLocation struct {
	ArtifactLocation sarifArtifact `json:"artifactLocation"`
	Region           sarifRegion   `json:"region"`
}

type sarifArtifact struct {
	URI       string `json:"uri"`
	URIBaseID string `json:"uriBaseId,omitempty"`
}

type sarifRegion struct {
	StartLine   int `json:"startLine"`
	StartColumn int `json:"startColumn"`
}

func newSARIFRun(dir string, findings []lint.Finding) sarifRun {
	const baseID = "%SRCROOT%"
	driver := sarifDriver{
		Name:           "conn3x lint",
		Version:        version.Version,
		InformationURI: "https://docs.conn3x.org/reference/cli/lint",
		Rules:          make([]sarifRule, 0, len(lint.Rules)),
	}
	for _, id := range slices.Sorted(maps.Keys(lint.Rules)) {
		rule := lint.Rules[id]
		driver.Rules = append(driver.Rules, sarifRule{
			ID:                   id,
			Name:                 rule.Name,
			ShortDescription:     sarifText{Text: rule.Description},
			DefaultConfiguration: sarifConfiguration{Level: rule.Severity},
		})
	}
	root := sarifFileURI(dir)
	root.Path = strings.TrimSuffix(root.Path, "/") + "/"
	run := sarifRun{
		Tool:               sarifTool{Driver: driver},
		OriginalURIBaseIDs: map[string]sarifArtifact{baseID: {URI: root.String()}},
		Results:            make([]sarifResult, 0, len(findings)),
	}
	for _, f := range findings {
		var artifact sarifArtifact
		if rel, err := filepath.Rel(dir, f.File); err == nil {
			uri := url.URL{Path: filepath.ToSlash(rel)}
			artifact = sarifArtifact{URI: uri.String(), URIBaseID: baseID}
		} else {
			uri := sarifFileURI(f.File)
			artifact = sarifArtifact{URI: uri.String()}
		}
		loc := sarifPhysicalLocation{
			ArtifactLocation: artifact,
			Region:           sarifRegion{StartLine: f.Line, StartColumn: f.Column},
		}
		run.Results = append(run.Results, sarifResult{
			RuleID: f.Rule.ID, Level: f.Rule.Severity, Message: sarifText{Text: f.Message},
			Locations: []sarifLocation{{PhysicalLocation: loc}},
		})
	}
	return run
}

func sarifFileURI(path string) url.URL {
	slashPath := filepath.ToSlash(path)
	uri := url.URL{Scheme: "file", Path: slashPath}
	if volume := filepath.ToSlash(filepath.VolumeName(path)); strings.HasPrefix(volume, "//") {
		host, tail, _ := strings.Cut(strings.TrimPrefix(slashPath, "//"), "/")
		uri.Host, uri.Path = host, "/"+tail
	} else if !strings.HasPrefix(slashPath, "/") {
		uri.Path = "/" + slashPath
	}
	return uri
}
