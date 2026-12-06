package inline

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/metafates/mangal/config"
	"github.com/metafates/mangal/filesystem"
	"github.com/metafates/mangal/source"
	"github.com/samber/mo"
	. "github.com/smartystreets/goconvey/convey"
	"github.com/spf13/viper"
)

// failingPagesSource serves one manga with three chapters; PagesOf fails for the second.
type failingPagesSource struct{ stubSource }

func (s failingPagesSource) Search(string) ([]*source.Manga, error) {
	return []*source.Manga{{Name: "Test", Source: s}}, nil
}

func (failingPagesSource) ChaptersOf(m *source.Manga) ([]*source.Chapter, error) {
	var chapters []*source.Chapter
	for i, name := range []string{"Chapter 1", "Chapter 2", "Chapter 3"} {
		chapters = append(chapters, &source.Chapter{Name: name, Index: uint16(i), Manga: m})
	}
	return chapters, nil
}

func (failingPagesSource) PagesOf(c *source.Chapter) ([]*source.Page, error) {
	if c.Index == 1 {
		return nil, errors.New("boom")
	}
	c.Pages = []*source.Page{{Index: 0, Chapter: c}}
	return c.Pages, nil
}

func TestRunReportsChapterErrors(t *testing.T) {
	Convey("Run reports each failed chapter on Err and returns a summary error", t, func() {
		filesystem.SetMemMapFs()
		So(config.Setup(), ShouldBeNil)
		viper.Set("downloader.path", "/dl")
		viper.Set("downloader.stop_on_error", false)
		viper.Set("metadata.fetch_anilist", false)

		filter, err := ParseChaptersFilter("all")
		So(err, ShouldBeNil)
		picker, err := ParseMangaPicker("", "first")
		So(err, ShouldBeNil)

		out, errOut := &bytes.Buffer{}, &bytes.Buffer{}
		options := &Options{
			Out:            out,
			Err:            errOut,
			Sources:        []source.Source{failingPagesSource{}},
			Download:       true,
			MangaPicker:    mo.Some(picker),
			ChaptersFilter: mo.Some(filter),
		}

		err = Run(options)

		So(err, ShouldNotBeNil)
		So(err.Error(), ShouldEqual, "1 of 3 chapters failed")
		So(strings.Split(strings.TrimSpace(out.String()), "\n"), ShouldHaveLength, 2)

		lines := strings.Split(strings.TrimSpace(errOut.String()), "\n")
		So(lines, ShouldHaveLength, 1)

		var event struct {
			Event    string `json:"event"`
			Position int    `json:"position"`
			Name     string `json:"name"`
			Error    string `json:"error"`
		}
		So(json.Unmarshal([]byte(lines[0]), &event), ShouldBeNil)
		So(event.Event, ShouldEqual, "chapter_error")
		So(event.Position, ShouldEqual, 1)
		So(event.Name, ShouldEqual, "Chapter 2")
		So(event.Error, ShouldContainSubstring, "boom")
	})
}
