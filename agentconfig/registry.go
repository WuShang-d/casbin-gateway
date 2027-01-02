// Copyright 2026 The casbin Authors. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package agentconfig

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/apache/casbin-gateway/proxy"
)

const (
	skillRegistrySearchUrl = "https://skills.sh/api/search"
	skillRegistryWebBase   = "https://skills.sh/"
	registryTimeout        = 15 * time.Second
	maxRegistryBodyBytes   = 2 << 20
)

// RegistrySkill is one entry returned by the online skills.sh directory.
type RegistrySkill struct {
	Id          string `json:"id"`
	SkillId     string `json:"skillId"`
	Name        string `json:"name"`
	Source      string `json:"source"`
	Installs    int    `json:"installs,omitempty"`
	Url         string `json:"url,omitempty"`
	Installable bool   `json:"installable"`
}

type registrySearchResponse struct {
	Skills []struct {
		Id       string `json:"id"`
		SkillId  string `json:"skillId"`
		Name     string `json:"name"`
		Source   string `json:"source"`
		Installs int    `json:"installs"`
	} `json:"skills"`
}

// SearchSkillRegistry queries the online skills.sh directory for matching skills.
func SearchSkillRegistry(query string, limit int) ([]*RegistrySkill, error) {
	q := strings.TrimSpace(query)
	if q == "" {
		return []*RegistrySkill{}, nil
	}
	if limit <= 0 {
		limit = 25
	}
	if limit > 50 {
		limit = 50
	}

	endpoint := fmt.Sprintf("%s?q=%s&limit=%d", skillRegistrySearchUrl, url.QueryEscape(q), limit)
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "casbin-gateway")

	client := &http.Client{Timeout: registryTimeout, Transport: proxy.Transport()}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("skills.sh could not be reached: %s", err.Error())
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("skills.sh answered %s", resp.Status)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxRegistryBodyBytes))
	if err != nil {
		return nil, err
	}

	var payload registrySearchResponse
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("skills.sh returned invalid JSON: %s", err.Error())
	}

	results := make([]*RegistrySkill, 0, len(payload.Skills))
	for _, entry := range payload.Skills {
		name := strings.TrimSpace(entry.Name)
		if name == "" {
			name = strings.TrimSpace(entry.SkillId)
		}
		source := strings.TrimSpace(entry.Source)
		_, _, _, repoErr := parseRepoUrl(source)
		installable := repoErr == nil && !strings.Contains(strings.Split(source, "/")[0], ".")

		webUrl := ""
		if id := strings.Trim(strings.TrimSpace(entry.Id), "/"); id != "" {
			webUrl = skillRegistryWebBase + id
		}

		results = append(results, &RegistrySkill{
			Id:          entry.Id,
			SkillId:     entry.SkillId,
			Name:        name,
			Source:      source,
			Installs:    entry.Installs,
			Url:         webUrl,
			Installable: installable,
		})
	}
	return results, nil
}
