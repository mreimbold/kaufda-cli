// Package kaufda provides the client for fetching offers from kaufda.de.
package kaufda

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const (
	baseURL        = "https://www.kaufda.de"
	offersPath     = "/Angebote/"
	defaultLimit   = 20
	requestTimeout = 30 * time.Second
	// regexMatchCount is the expected number of regex submatches.
	regexMatchCount = 2
	// replaceOnce limits string replacement to a single occurrence.
	replaceOnce = 1
	// zeroLimit is used for limit validation.
	zeroLimit = 0
	// initialCapacity for slice allocation.
	initialCapacity = 0
	// emptyString is used for string comparisons.
	emptyString = ""
	// userAgent is the browser user-agent for requests.
	userAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) " +
		"AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"
	// acceptHeader is the Accept header value.
	acceptHeader = "text/html,application/xhtml+xml," +
		"application/xml;q=0.9,*/*;q=0.8"
)

// Static errors.
var (
	// ErrEmptyQuery is returned when the search query is empty.
	ErrEmptyQuery = errors.New("empty search query")
	// ErrNextDataNotFound is returned when __NEXT_DATA__ is missing.
	ErrNextDataNotFound = errors.New("__NEXT_DATA__ not found")
	// ErrUnexpectedStatus is returned for non-200 HTTP responses.
	ErrUnexpectedStatus = errors.New("unexpected status code")
)

// Client fetches offer data from kaufda.de.
type Client struct {
	httpClient *http.Client
}

// NewClient creates a new Kaufda client.
func NewClient() *Client {
	return &Client{
		httpClient: newHTTPClient(),
	}
}

func newHTTPClient() *http.Client {
	//nolint:exhaustruct // Only Timeout is needed.
	return &http.Client{
		Timeout: requestTimeout,
	}
}

// Offer represents a product offer.
type Offer struct {
	ID              string    `json:"id"`
	Title           string    `json:"title"`
	Description     string    `json:"description"`
	Brand           string    `json:"brand"`
	PublisherID     string    `json:"publisherId"`
	PublisherName   string    `json:"publisherName"`
	Price           float64   `json:"price"`
	PriceFormatted  string    `json:"priceFormatted"`
	PriceByBaseUnit string    `json:"priceByBaseUnit"`
	ValidFrom       time.Time `json:"validFrom"`
	ValidUntil      time.Time `json:"validUntil"`
	ImageURL        string    `json:"imageUrl"`
	BrochureID      string    `json:"brochureId"`
	BrochurePage    int       `json:"brochurePage"`
}

// SearchResult contains the search response.
type SearchResult struct {
	Query      string  `json:"query"`
	TotalItems int     `json:"totalItems"`
	Offers     []Offer `json:"offers"`
}

// Search fetches offers for a given query.
func (c *Client) Search(
	ctx context.Context,
	query string,
	city string,
	limit int,
) (*SearchResult, error) {
	if query == "" {
		return nil, ErrEmptyQuery
	}

	effectiveLimit := resolveLimit(limit)
	searchURL := buildSearchURL(city, query)

	req, err := http.NewRequestWithContext(
		ctx, http.MethodGet, searchURL, nil,
	)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	setRequestHeaders(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http request: %w", err)
	}

	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(
			"%w: %d", ErrUnexpectedStatus, resp.StatusCode,
		)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	offers, err := parseNextData(body)
	if err != nil {
		return nil, fmt.Errorf("parse response: %w", err)
	}

	if len(offers) > effectiveLimit {
		offers = offers[:effectiveLimit]
	}

	return &SearchResult{
		Query:      query,
		TotalItems: len(offers),
		Offers:     offers,
	}, nil
}

func resolveLimit(limit int) int {
	if limit <= zeroLimit {
		return defaultLimit
	}

	return limit
}

func buildSearchURL(city, query string) string {
	searchURL := baseURL

	if city != emptyString {
		searchURL += "/" + url.PathEscape(city)
	}

	searchURL += offersPath + url.PathEscape(query)

	return searchURL
}

func setRequestHeaders(req *http.Request) {
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", acceptHeader)
	req.Header.Set("Accept-Language", "de-DE,de;q=0.9,en;q=0.8")
}

// nextDataRegex matches the __NEXT_DATA__ script content.
var nextDataRegex = regexp.MustCompile(
	`<script id="__NEXT_DATA__" type="application/json">(.+?)</script>`,
)

// nextDataResponse represents the __NEXT_DATA__ JSON structure.
type nextDataResponse struct {
	Props nextDataProps `json:"props"`
}

type nextDataProps struct {
	PageProps nextDataPageProps `json:"pageProps"`
}

type nextDataPageProps struct {
	PageInformation nextDataPageInfo `json:"pageInformation"`
}

type nextDataPageInfo struct {
	Offers nextDataOffers `json:"offers"`
}

type nextDataOffers struct {
	Main nextDataMain `json:"main"`
}

type nextDataMain struct {
	Items []rawOffer `json:"items"`
}

func parseNextData(body []byte) ([]Offer, error) {
	matches := nextDataRegex.FindSubmatch(body)
	if len(matches) < regexMatchCount {
		return nil, ErrNextDataNotFound
	}

	var nextData nextDataResponse

	err := json.Unmarshal(matches[1], &nextData)
	if err != nil {
		return nil, fmt.Errorf("unmarshal next data: %w", err)
	}

	rawOffers := nextData.Props.PageProps.PageInformation.Offers.Main.Items

	return deduplicateOffers(rawOffers), nil
}

func deduplicateOffers(rawOffers []rawOffer) []Offer {
	offers := make([]Offer, initialCapacity, len(rawOffers))
	seen := make(map[string]bool)

	for _, raw := range rawOffers {
		dedupKey := buildDedupKey(raw)

		if seen[dedupKey] {
			continue
		}

		seen[dedupKey] = true

		offer := convertOffer(raw)
		offers = append(offers, offer)
	}

	return offers
}

func buildDedupKey(raw rawOffer) string {
	// Dedup: title + price + publisher
	return fmt.Sprintf(
		"%s|%.2f|%s",
		raw.Title,
		raw.Prices.MainPrice,
		raw.PublisherName,
	)
}

// rawOffer represents the raw JSON offer structure.
type rawOffer struct {
	ID            string         `json:"id"`
	Title         string         `json:"title"`
	Description   string         `json:"description"`
	Brand         string         `json:"brand"`
	PublisherID   string         `json:"publisherId"`
	PublisherName string         `json:"publisherName"`
	ValidFrom     string         `json:"validFrom"`
	ValidUntil    string         `json:"validUntil"`
	Prices        rawOfferPrices `json:"prices"`
	OfferImages   rawOfferImages `json:"offerImages"`
	ParentContent rawParent      `json:"parentContent"`
}

type rawOfferPrices struct {
	MainPrice          float64 `json:"mainPrice"`
	MainPriceFormatted string  `json:"mainPriceFormatted"`
	PriceByBaseUnit    string  `json:"priceByBaseUnit"`
}

type rawOfferImages struct {
	URL rawImageURL `json:"url"`
}

type rawImageURL struct {
	Normal string `json:"normal"`
}

type rawParent struct {
	ID   string      `json:"id"`
	Page rawPageInfo `json:"page"`
}

type rawPageInfo struct {
	Number int `json:"number"`
}

func convertOffer(raw rawOffer) Offer {
	validFrom, _ := parseTime(raw.ValidFrom)
	validUntil, _ := parseTime(raw.ValidUntil)

	return Offer{
		ID:              raw.ID,
		Title:           raw.Title,
		Description:     raw.Description,
		Brand:           raw.Brand,
		PublisherID:     raw.PublisherID,
		PublisherName:   raw.PublisherName,
		Price:           raw.Prices.MainPrice,
		PriceFormatted:  raw.Prices.MainPriceFormatted,
		PriceByBaseUnit: raw.Prices.PriceByBaseUnit,
		ValidFrom:       validFrom,
		ValidUntil:      validUntil,
		ImageURL:        raw.OfferImages.URL.Normal,
		BrochureID:      raw.ParentContent.ID,
		BrochurePage:    raw.ParentContent.Page.Number,
	}
}

func parseTime(timeStr string) (time.Time, error) {
	if timeStr == "" {
		return time.Time{}, nil
	}

	// Handle format: 2025-12-28T23:00:00.000+0000
	normalized := strings.Replace(timeStr, "+0000", "Z", replaceOnce)

	parsed, err := time.Parse(time.RFC3339, normalized)
	if err != nil {
		return time.Time{}, fmt.Errorf("parse time %q: %w", timeStr, err)
	}

	return parsed, nil
}
