package utils

import (
	"encoding/xml"
	"fmt"
	"io/ioutil"
	"net/http"
)

type Feed struct {
	Entries []Entry `xml:"entry"`
}

type Entry struct {
	ID      string   `xml:"id"`
	Title   string   `xml:"title"`
	Summary string   `xml:"summary"`
	Authors []Author `xml:"author"`
	Links   []Link   `xml:"link"`
}

type Author struct {
	Name string `xml:"name"`
}

type Link struct {
	Title string `xml:"title"`
	Href  string `xml:"href,attr"`
	Rel   string `xml:"rel,attr"`
}

func FetchFromArxiv(query string) ([]Entry, error) {
	url := fmt.Sprintf(
		"http://export.arxiv.org/api/query?search_query=all:%s&start=0&max_results=5",
		query,
	)

	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, _ := ioutil.ReadAll(resp.Body)

	var feed Feed
	err = xml.Unmarshal(body, &feed)
	if err != nil {
		return nil, err
	}

	return feed.Entries, nil
}
