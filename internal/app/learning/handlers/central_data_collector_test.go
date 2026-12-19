package handlers

import (
	"reflect"
	"testing"

	"openappsec.io/smartsync-service/models"
)

func TestMergeAgentBatches(t *testing.T) {
	var collector CentralDataCollector
	collector.MergeData(&models.CentralDataWrapper{})
	batch := func(values ...*string) *models.CentralDataWrapper {
		return &models.CentralDataWrapper{Data: &models.CentralData{
			TrustedSources: values,
			Logger: map[string]models.LoggerEntry{"asset": {
				TotalSources: values,
				Indicators:   map[string][]*string{"key": values},
				Types:        map[string][]*string{"type": values},
			}},
		}}
	}
	a, b, c, duplicate := "A", "B", "C", "A"
	first := batch(&a, &b, &duplicate, nil)
	second := batch(&b, &c)
	collector.MergeData(first)
	collector.MergeData(second)
	collector.MergeData(second)
	if got, want := collector.GetData(), batch(&a, &b, &c).Data; !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected merge: %+v", got)
	}
	if !reflect.DeepEqual(first, batch(&a, &b, &duplicate, nil)) {
		t.Fatal("input changed during merge")
	}
	collector.ClearMergedData()
	if len(collector.GetData().Logger) != 0 {
		t.Fatal("state leaked between windows")
	}
}
