package cli

import (
	"encoding/json"

	"github.com/Artem13-web/music-plays-analyzer/analyzer"
)

type periodChange struct {
	Period int                `json:"period"`
	Plays  analyzer.PlayCount `json:"plays"`
	Change analyzer.PlayCount `json:"change"`
}

type changesReport struct {
	Artist  string         `json:"artist"`
	Periods []periodChange `json:"periods"`
}

func encodeChanges(series analyzer.MusicSeries) ([]byte, error) {
	values := series.Values()
	doc := changesReport{Artist: series.Artist(), Periods: make([]periodChange, 0, len(values))}
	for i := 1; i < len(values); i++ {
		doc.Periods = append(doc.Periods, periodChange{
			Period: i + 1,
			Plays:  values[i],
			Change: values[i] - values[i-1],
		})
	}
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}
