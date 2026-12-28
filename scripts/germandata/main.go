package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"time"

	"go.laravel.com/date"
)

const maxDownload = 8 << 20

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: germandata rates|banks [flags]")
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "rates":
		err = runRates(os.Args[2:])
	case "banks":
		err = runBanks(os.Args[2:])
	default:
		err = fmt.Errorf("unknown source %q", os.Args[1])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func flags(name, target string) (*flag.FlagSet, *string, func() (date.Date, error)) {
	set := flag.NewFlagSet(name, flag.ExitOnError)
	path := set.String("target", target, "data file to update")
	today := set.String("today", "", "date of the run, YYYY-MM-DD (default: today in Berlin)")
	return set, path, func() (date.Date, error) {
		if *today != "" {
			return date.Parse(*today)
		}
		berlin, err := time.LoadLocation("Europe/Berlin")
		if err != nil {
			return date.Date{}, err
		}
		return date.Of(time.Now().In(berlin)), nil
	}
}

func fetch(raw, host string) ([]byte, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host != host {
		return nil, fmt.Errorf("refusing to download %q: expected https://%s", raw, host)
	}
	client := http.Client{Timeout: time.Minute, CheckRedirect: func(r *http.Request, _ []*http.Request) error {
		if r.URL.Scheme != "https" || r.URL.Host != host {
			return fmt.Errorf("redirect away from %s to %s", host, r.URL)
		}
		return nil
	}}
	req, err := http.NewRequest(http.MethodGet, raw, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "reference-data-updater")
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusOK:
	case http.StatusForbidden, http.StatusTooManyRequests, http.StatusServiceUnavailable:
		return nil, fmt.Errorf("%s answered HTTP %d for %s; the site may be refusing automated requests, so save the file in a browser and pass it to the updater (see -h)", host, res.StatusCode, raw)
	default:
		return nil, fmt.Errorf("%s answered HTTP %d for %s", host, res.StatusCode, raw)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, maxDownload+1))
	if err != nil {
		return nil, err
	}
	if len(body) > maxDownload {
		return nil, errors.New("download larger than expected: " + raw)
	}
	return body, nil
}
