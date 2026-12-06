package source

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func ptr(f float64) *float64 { return &f }

func TestParseChapterNumber(t *testing.T) {
	Convey("Given chapter names", t, func() {
		cases := map[string]*float64{
			"Chapter 51":              ptr(51),
			"Chapter 51 - The Sea":    ptr(51),
			"Chapter 51.5":            ptr(51.5),
			"Vol.3 Ch.12":             ptr(12),
			"Vol. 3 Chapter 12: Rain": ptr(12),
			"Episode 7":               ptr(7),
			"147":                     ptr(147),
			"Oneshot":                 nil,
			"Extra":                   nil,
			"Vol.3":                   nil,
		}

		for name, want := range cases {
			got := ParseChapterNumber(name)
			if want == nil {
				So(got, ShouldBeNil)
			} else {
				So(got, ShouldNotBeNil)
				So(*got, ShouldEqual, *want)
			}
		}
	})
}
