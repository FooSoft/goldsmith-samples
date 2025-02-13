package main

import (
	"flag"
	"log"

	"codeberg.org/foosoft/goldsmith"
	"codeberg.org/foosoft/goldsmith/devserver"
	"codeberg.org/foosoft/goldsmith/plugins/absolute"
	"codeberg.org/foosoft/goldsmith/plugins/breadcrumbs"
	"codeberg.org/foosoft/goldsmith/plugins/collection"
	"codeberg.org/foosoft/goldsmith/plugins/document"
	"codeberg.org/foosoft/goldsmith/plugins/frontmatter"
	"codeberg.org/foosoft/goldsmith/plugins/index"
	"codeberg.org/foosoft/goldsmith/plugins/layout"
	"codeberg.org/foosoft/goldsmith/plugins/markdown"
	"codeberg.org/foosoft/goldsmith/plugins/summary"
	"codeberg.org/foosoft/goldsmith/plugins/syntax"
	"codeberg.org/foosoft/goldsmith/plugins/tags"
	"codeberg.org/foosoft/goldsmith/plugins/thumbnail"
	"github.com/PuerkitoBio/goquery"
)

func fixup(file *goldsmith.File, doc *goquery.Document) error {
	doc.Find("table").AddClass("table").Find("thead").AddClass("thead-light")
	doc.Find("blockquote").AddClass("blockquote")
	doc.Find("img[src*='thumb']").Each(func(i int, s *goquery.Selection) {
		thumbLink := s.ParentFiltered("a")
		thumbLink.AddClass("img-thumbnail", "img-thumbnail-inline")
		thumbLink.SetAttr("data-title", s.AttrOr("alt", ""))
		thumbLink.SetAttr("data-toggle", "lightbox")
		thumbLink.SetAttr("data-gallery", "gallery")
	})

	return nil
}

type builder struct{}

func (self *builder) Build(contentDir, buildDir, cacheDir string) {
	tagMeta := map[string]interface{}{
		"Area":        "tags",
		"CrumbParent": "tags",
		"Layout":      "tag",
	}

	indexMeta := map[string]interface{}{
		"Layout": "index",
	}

	gs := goldsmith.Goldsmith{CacheDir: cacheDir}
	errs := gs.Begin(contentDir).
		Chain(frontmatter.New()).
		Chain(markdown.New()).
		Chain(summary.New()).
		Chain(collection.New()).
		Chain(index.New(indexMeta)).
		Chain(tags.New().IndexMeta(tagMeta)).
		Chain(breadcrumbs.New()).
		Chain(layout.New()).
		Chain(syntax.New().Placement(syntax.PlaceInline)).
		Chain(document.New(fixup)).
		Chain(thumbnail.New()).
		Chain(absolute.New()).
		End(buildDir)

	for _, err := range errs {
		log.Print(err)
	}
}

func main() {
	port := flag.Int("port", 8080, "server port")
	flag.Parse()

	devserver.DevServe(new(builder), *port, "content", "build", "cache")
}
