package inline

import (
	"testing"

	"github.com/metafates/mangal/source"
	"github.com/samber/mo"
	. "github.com/smartystreets/goconvey/convey"
	"github.com/spf13/viper"
)

type stubSource struct{}

func (stubSource) Name() string                                    { return "stub" }
func (stubSource) ID() string                                      { return "stub" }
func (stubSource) Search(string) ([]*source.Manga, error)          { return nil, nil }
func (stubSource) PagesOf(*source.Chapter) ([]*source.Page, error) { return nil, nil }
func (stubSource) ChaptersOf(m *source.Manga) ([]*source.Chapter, error) {
	return []*source.Chapter{
		{Name: "Chapter 1", Manga: m},
		{Name: "Oneshot", Manga: m},
	}, nil
}

func TestPrepareMangaSetsNumber(t *testing.T) {
	Convey("prepareManga fills chapter numbers", t, func() {
		viper.Set("metadata.fetch_anilist", false)

		filter, err := ParseChaptersFilter("all")
		So(err, ShouldBeNil)

		manga := &source.Manga{Name: "Test", Source: stubSource{}}
		options := &Options{ChaptersFilter: mo.Some(filter)}

		So(prepareManga(manga, options), ShouldBeNil)

		out, err := asJson([]*source.Manga{manga}, options)
		So(err, ShouldBeNil)
		So(string(out), ShouldContainSubstring, `"number":1`)
		So(string(out), ShouldContainSubstring, `"number":null`)
	})
}
