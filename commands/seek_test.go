package commands_test

import (
	"testing"

	"github.com/ambientsound/pms/commands"
	"github.com/ambientsound/pms/mpd"
)

var seekTests = []commands.Test{
	// Valid forms
	{`-2`, true, nil, nil, []string{}},
	{`+13`, true, nil, nil, []string{}},
	{`1329`, true, nil, nil, []string{}},

	// Invalid forms
	{`nan`, false, nil, nil, []string{}},
	{`+++1`, false, nil, nil, []string{}},
	{`-foo`, false, nil, nil, []string{}},
	{`$1`, false, nil, nil, []string{}},
}

func TestSeek(t *testing.T) {
	commands.TestVerb(t, "seek", seekTests)
}

func TestSeekTrackDuration(t *testing.T) {
	playing := func(data *commands.TestData) {
		data.Api.Db().SetPlayerStatus(mpd.PlayerStatus{Elapsed: 290, Time: 301})
	}
	commands.TestVerb(t, "seek", []commands.Test{
		{`+20`, false, playing, nil, []string{}},
		{`302`, false, playing, nil, []string{}},
		{`+10`, true, playing, nil, []string{}},
		{`301`, true, playing, nil, []string{}},
	})
}
