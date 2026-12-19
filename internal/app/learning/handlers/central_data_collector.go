// Copyright (C) 2022 Check Point Software Technologies Ltd. All rights reserved.

// Licensed under the Apache License, Version 2.0 (the "License");
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package handlers

import (
	"context"
	"time"

	"openappsec.io/log"

	"openappsec.io/smartsync-service/models"
)

// CentralDataCollector implements centralized data collection logic
type CentralDataCollector struct {
	ids  models.SyncID
	repo Repository
	data *models.CentralData
}

// NewCentralDataCollector creates a new instance of CentralDataCollector
func NewCentralDataCollector(ids models.SyncID, repo Repository) *CentralDataCollector {
	log.Debugf("NewCentralDataCollector ids: %+v", ids)
	return &CentralDataCollector{
		ids:  ids,
		repo: repo,
	}
}

// NewDataStruct creates a new data structure for centralized data collection
func (c *CentralDataCollector) NewDataStruct() interface{} {
	log.Debugf("CentralDataCollector.NewDataStruct ids: %+v", c.ids)
	return &models.CentralDataWrapper{}
}

// MergeData combines agents in arrival order. Ignore missing payloads and
// keep independent maps so a later merge cannot change the original input.
func (c *CentralDataCollector) MergeData(data interface{}) {
	wrapper, ok := data.(*models.CentralDataWrapper)
	if !ok || wrapper == nil || wrapper.Data == nil {
		return
	}
	if c.data == nil {
		c.data = &models.CentralData{Logger: make(map[string]models.LoggerEntry)}
	}
	incoming := wrapper.Data
	c.data.TrustedSources = mergeSources(c.data.TrustedSources, incoming.TrustedSources)
	for key, item := range incoming.Logger {
		entry := c.data.Logger[key]
		entry.TotalSources = mergeSources(entry.TotalSources, item.TotalSources)
		entry.Indicators = mergeGroups(entry.Indicators, item.Indicators)
		entry.Types = mergeGroups(entry.Types, item.Types)
		c.data.Logger[key] = entry
	}
}

func mergeGroups(dst, src map[string][]*string) map[string][]*string {
	if dst == nil {
		dst = make(map[string][]*string, len(src))
	}
	for key, items := range src {
		dst[key] = mergeSources(dst[key], items)
	}
	return dst
}

// Retain the first occurrence of each value, even within a single batch.
func mergeSources(previous, incoming []*string) []*string {
	seen := make(map[string]struct{}, len(previous)+len(incoming))
	result := make([]*string, 0, len(previous)+len(incoming))
	for _, group := range [][]*string{previous, incoming} {
		for _, value := range group {
			if value == nil {
				continue
			}
			if _, ok := seen[*value]; ok {
				continue
			}
			seen[*value] = struct{}{}
			result = append(result, value)
		}
	}
	return result
}

// ClearMergedData releases references to merged central data to free memory between runs.
func (c *CentralDataCollector) ClearMergedData() {
	c.data = nil
}

// GetData returns the collected data from the centralized data collector
func (c *CentralDataCollector) GetData() *models.CentralData {
	if c.data == nil {
		// Return empty structure instead of nil to prevent panics
		return &models.CentralData{
			TrustedSources: []*string{},
			Logger:         map[string]models.LoggerEntry{},
		}
	}
	return c.data
}

// GetAllHandlers returns a map of ids to handlers for centralized data
func (c *CentralDataCollector) GetAllHandlers(ctx context.Context, baseIds models.SyncID, tuningDecisions models.TuningEvents) map[models.SyncID]models.SyncHandler {
	log.WithContext(ctx).Debugf("CentralDataCollector.GetAllHandlers baseIds: %+v", baseIds)
	handlers := map[models.SyncID]models.SyncHandler{}
	for _, syncType := range models.SyncTypes {
		ids := baseIds
		ids.Type = syncType
		var handler models.SyncHandler
		switch syncType {
		case models.IndicatorsConfidence:
			params := models.ConfidenceParams{
				MinSources:     3,
				MinIntervals:   5,
				RatioThreshold: 0.8,
				NullObject:     "",
				Interval:       2 * time.Hour,
			}
			handler = NewConfidenceCalculator(ids, params, tuningDecisions, c.repo)
		case models.IndicatorsTrusted:
			handler = NewTrustedSources(ids)
		case models.ScannersDetector:
			// do nothing - is handled as a dependency in indicators confidence
		case models.TypesConfidence:
			params := models.ConfidenceParams{
				MinSources:     10,
				MinIntervals:   5,
				RatioThreshold: 0.8,
				NullObject:     "unknown",
				Interval:       time.Hour,
			}
			handler = NewConfidenceCalculator(ids, params, tuningDecisions, c.repo)
		case models.TypesTrusted:
			handler = NewTrustedSources(ids)
		}
		if handler != nil {
			handlers[ids] = handler
		}
	}
	return handlers
}
