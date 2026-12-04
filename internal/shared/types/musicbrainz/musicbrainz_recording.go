package musicbrainz

import (
	"github.com/moongas-org/moongas-mediascan-go/internal/shared/types"
	"gopkg.in/yaml.v3"
)

// MusicBrainzRecording identifies a MusicBrainz recording.
type MusicBrainzRecording struct {
	ID               string    `yaml:"id" json:"id"`
	Title            *string   `yaml:"title,omitempty" json:"title,omitempty"`
	Length           *int      `yaml:"length,omitempty" json:"length,omitempty"`
	Video            *bool     `yaml:"video,omitempty" json:"video,omitempty"`
	Disambiguation   *string   `yaml:"disambiguation,omitempty" json:"disambiguation,omitempty"`
	FirstReleaseDate *string   `yaml:"firstReleaseDate,omitempty" json:"firstReleaseDate,omitempty"`
	ISRCs            *[]string `yaml:"isrcs,omitempty" json:"isrcs,omitempty"`
}

func (m *MusicBrainzRecording) UnmarshalJSON(data []byte) error {
	type musicBrainzRecording MusicBrainzRecording
	var decoded musicBrainzRecording
	if err := types.DecodeRequiredJSON(data, &decoded, "id"); err != nil {
		return err
	}
	*m = MusicBrainzRecording(decoded)
	return nil
}

func (m *MusicBrainzRecording) UnmarshalYAML(node *yaml.Node) error {
	type musicBrainzRecording MusicBrainzRecording
	var decoded musicBrainzRecording
	if err := types.DecodeRequiredYAML(node, &decoded, "id"); err != nil {
		return err
	}
	*m = MusicBrainzRecording(decoded)
	return nil
}
