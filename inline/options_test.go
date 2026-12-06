package inline

import (
	"testing"

	"github.com/metafates/mangal/source"
	. "github.com/smartystreets/goconvey/convey"
)

func TestParseChaptersFilterList(t *testing.T) {
	chapters := make([]*source.Chapter, 10)
	for i := range chapters {
		chapters[i] = &source.Chapter{Name: "c" + string(rune('0'+i))}
	}

	names := func(selected []*source.Chapter) []string {
		result := make([]string, len(selected))
		for i, chapter := range selected {
			result[i] = chapter.Name
		}
		return result
	}

	apply := func(description string) ([]*source.Chapter, error) {
		filter, err := ParseChaptersFilter(description)
		if err != nil {
			return nil, err
		}
		return filter(chapters)
	}

	Convey("Given a list of indexes and ranges", t, func() {
		Convey("It selects them in order", func() {
			selected, err := apply("1,3,5-7")
			So(err, ShouldBeNil)
			So(names(selected), ShouldResemble, []string{"c1", "c3", "c5", "c6", "c7"})
		})

		Convey("It sorts and removes duplicates", func() {
			selected, err := apply("7,1,1-2")
			So(err, ShouldBeNil)
			So(names(selected), ShouldResemble, []string{"c1", "c2", "c7"})
		})

		Convey("It rejects out of range positions", func() {
			_, err := apply("2,12")
			So(err, ShouldNotBeNil)
			So(err.Error(), ShouldContainSubstring, "out of range (0-9)")
		})

		Convey("It rejects malformed lists", func() {
			for _, description := range []string{"1,", ",1", "1,a"} {
				_, err := ParseChaptersFilter(description)
				So(err, ShouldNotBeNil)
			}
		})
	})

	Convey("Existing selectors still work", t, func() {
		selected, err := apply("2-4")
		So(err, ShouldBeNil)
		So(names(selected), ShouldResemble, []string{"c2", "c3", "c4"})

		selected, err = apply("all")
		So(err, ShouldBeNil)
		So(selected, ShouldHaveLength, 10)

		selected, err = apply("@c9@")
		So(err, ShouldBeNil)
		So(names(selected), ShouldResemble, []string{"c9"})
	})
}
