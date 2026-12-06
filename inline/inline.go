package inline

import (
	"encoding/json"
	"fmt"
	"github.com/metafates/mangal/downloader"
	"github.com/metafates/mangal/key"
	"github.com/metafates/mangal/log"
	"github.com/metafates/mangal/source"
	"github.com/spf13/viper"
	"io"
	"os"
)

func Run(options *Options) (err error) {
	if options.Out == nil {
		options.Out = os.Stdout
	}

	if options.Err == nil {
		options.Err = os.Stderr
	}

	var mangas []*source.Manga
	for _, src := range options.Sources {
		m, err := src.Search(options.Query)
		if err != nil {
			return err
		}

		mangas = append(mangas, m...)
	}

	if options.MangaPicker.IsAbsent() && options.ChaptersFilter.IsAbsent() {
		if viper.GetBool(key.MetadataFetchAnilist) {
			for _, manga := range mangas {
				_ = manga.PopulateMetadata(func(string) {})
			}
		}

		marshalled, err := asJson(mangas, options)
		if err != nil {
			return err
		}

		_, err = options.Out.Write(marshalled)
		return err
	}

	// manga picker can only be none if json is set
	if options.MangaPicker.IsAbsent() {
		// preload all chapters
		for _, manga := range mangas {
			if err = prepareManga(manga, options); err != nil {
				return err
			}
		}

		marshalled, err := asJson(mangas, options)
		if err != nil {
			return err
		}

		_, err = options.Out.Write(marshalled)
		return err
	}

	var chapters []*source.Chapter

	if len(mangas) == 0 {
		if options.Json {
			marshalled, err := asJson([]*source.Manga{}, options)
			if err != nil {
				return err
			}

			_, err = options.Out.Write(marshalled)
			return err
		}

		return nil
	}

	manga := options.MangaPicker.MustGet()(mangas)

	if manga == nil {
		if options.Json {
			marshalled, err := asJson([]*source.Manga{}, options)
			if err != nil {
				return err
			}

			_, err = options.Out.Write(marshalled)
			return err
		}

		return nil
	}

	chapters, err = manga.Source.ChaptersOf(manga)
	if err != nil {
		return err
	}

	// positions in the unfiltered list, so errors can be matched to chapters
	positions := make(map[*source.Chapter]int, len(chapters))
	for i, chapter := range chapters {
		positions[chapter] = i
	}

	if options.ChaptersFilter.IsPresent() {
		chapters, err = options.ChaptersFilter.MustGet()(chapters)
		if err != nil {
			return err
		}
	}

	if options.Json {
		if err = prepareManga(manga, options); err != nil {
			return err
		}

		marshalled, err := asJson([]*source.Manga{manga}, options)
		if err != nil {
			return err
		}

		_, err = options.Out.Write(marshalled)
		return err
	}

	failed := 0

	for _, chapter := range chapters {
		if options.Download {
			path, err := downloader.Download(chapter, func(string) {})
			if err != nil {
				if viper.GetBool(key.DownloaderStopOnError) {
					return err
				}

				failed++
				reportChapterError(options.Err, positions[chapter], chapter, err)
				continue
			}

			_, err = options.Out.Write([]byte(path + "\n"))
			if err != nil {
				log.Warn(err)
			}
		} else {
			err := downloader.Read(chapter, func(string) {})
			if err != nil {
				return err
			}
		}
	}

	if failed > 0 {
		return fmt.Errorf("%d of %d chapters failed", failed, len(chapters))
	}

	return nil
}

// reportChapterError writes one JSON line describing a failed chapter download.
func reportChapterError(w io.Writer, position int, chapter *source.Chapter, err error) {
	line, mErr := json.Marshal(struct {
		Event    string `json:"event"`
		Position int    `json:"position"`
		Name     string `json:"name"`
		Error    string `json:"error"`
	}{"chapter_error", position, chapter.Name, err.Error()})
	if mErr != nil {
		log.Warn(mErr)
		return
	}

	if _, wErr := w.Write(append(line, '\n')); wErr != nil {
		log.Warn(wErr)
	}
}
