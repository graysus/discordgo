package discordgo

import (
	"testing"
)

func TestGetFluxerInfo(t *testing.T) {
	t.Run("test fluxer get info", func(t *testing.T) {
		inf, err := GetFluxerInstanceInfo("https://fluxer.com/")
		if err != nil {
			t.Error(err)
		}

		t.Log(inf)
	})

	t.Run("test fluxer setup", func(t *testing.T) {
		sess, err := New("N/A")

		if err != nil {
			t.Error(err)
			return
		}

		if err = sess.SetupFluxer("https://fluxer.com/"); err != nil {
			t.Error(err)
			return
		}

		t.Log(sess.Endpoints.API)
	})
}
