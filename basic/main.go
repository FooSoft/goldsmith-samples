package main

import (
	"flag"
	"log"

	"codeberg.org/foosoft/goldsmith"
	"codeberg.org/foosoft/goldsmith/devserver"
	"codeberg.org/foosoft/goldsmith/filters/condition"
	"codeberg.org/foosoft/goldsmith/plugins/frontmatter"
	"codeberg.org/foosoft/goldsmith/plugins/layout"
	"codeberg.org/foosoft/goldsmith/plugins/markdown"
	"codeberg.org/foosoft/goldsmith/plugins/minify"
)

type builder struct {
	dist bool
}

func (self *builder) Build(srcDir, dstDir, cacheDir string) {
	var gs goldsmith.Goldsmith
	errs := gs.Begin(srcDir).
		Chain(frontmatter.New()).
		Chain(markdown.New()).
		Chain(layout.New()).
		FilterPush(condition.New(self.dist)).
		Chain(minify.New()).
		FilterPop().
		End(dstDir)

	for _, err := range errs {
		log.Print(err)
	}
}

func main() {
	port := flag.Int("port", 8080, "server port")
	dist := flag.Bool("dist", false, "final dist mode")
	flag.Parse()

	devserver.DevServe(&builder{*dist}, *port, "content", "build", "cache")
}
