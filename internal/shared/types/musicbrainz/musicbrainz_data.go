package musicbrainz

import (
	"github.com/moongas-org/moongas-mediascan-go/internal/shared/types"
	"gopkg.in/yaml.v3"
)

// MusicBrainzData contains MusicBrainz recordings associated with a track.
type MusicBrainzData struct {
	Recordings []MusicBrainzRecording `yaml:"recordings" json:"recordings"`
}

func (m *MusicBrainzData) UnmarshalJSON(data []byte) error {
	type musicBrainzData MusicBrainzData
	var decoded musicBrainzData
	if err := types.DecodeRequiredJSON(data, &decoded, "recordings"); err != nil {
		return err
	}
	*m = MusicBrainzData(decoded)
	return nil
}

func (m *MusicBrainzData) UnmarshalYAML(node *yaml.Node) error {
	type musicBrainzData MusicBrainzData
	var decoded musicBrainzData
	if err := types.DecodeRequiredYAML(node, &decoded, "recordings"); err != nil {
		return err
	}
	*m = MusicBrainzData(decoded)
	return nil
}
