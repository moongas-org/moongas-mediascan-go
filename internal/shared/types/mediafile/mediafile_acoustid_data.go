package mediafile

import (
	"github.com/moongas-org/moongas-mediascan-go/internal/shared/types"
	"github.com/moongas-org/moongas-mediascan-go/internal/shared/types/musicbrainz"
	"gopkg.in/yaml.v3"
)

// MediaFileAcoustIDData represents a response from the AcoustID API.
type MediaFileAcoustIDData struct {
	Results []MediaFileAcoustIDResult `yaml:"results" json:"results"`
	Status  string                    `yaml:"status" json:"status"`
}

// MediaFileAcoustIDResult contains an AcoustID match and its recordings.
type MediaFileAcoustIDResult struct {
	ID         string                             `yaml:"id" json:"id"`
	Recordings []musicbrainz.MusicBrainzRecording `yaml:"recordings" json:"recordings"`
	Score      float64                            `yaml:"score" json:"score"`
}

func (a *MediaFileAcoustIDData) UnmarshalJSON(data []byte) error {
	type acoustIDData MediaFileAcoustIDData
	var decoded acoustIDData
	if err := types.DecodeRequiredJSON(data, &decoded, "results", "status"); err != nil {
		return err
	}
	*a = MediaFileAcoustIDData(decoded)
	return nil
}

func (a *MediaFileAcoustIDData) UnmarshalYAML(node *yaml.Node) error {
	type acoustIDData MediaFileAcoustIDData
	var decoded acoustIDData
	if err := types.DecodeRequiredYAML(node, &decoded, "results", "status"); err != nil {
		return err
	}
	*a = MediaFileAcoustIDData(decoded)
	return nil
}

func (a *MediaFileAcoustIDResult) UnmarshalJSON(data []byte) error {
	type acoustIDResult MediaFileAcoustIDResult
	var decoded acoustIDResult
	if err := types.DecodeRequiredJSON(data, &decoded, "id", "recordings", "score"); err != nil {
		return err
	}
	*a = MediaFileAcoustIDResult(decoded)
	return nil
}

func (a *MediaFileAcoustIDResult) UnmarshalYAML(node *yaml.Node) error {
	type acoustIDResult MediaFileAcoustIDResult
	var decoded acoustIDResult
	if err := types.DecodeRequiredYAML(node, &decoded, "id", "recordings", "score"); err != nil {
		return err
	}
	*a = MediaFileAcoustIDResult(decoded)
	return nil
}
