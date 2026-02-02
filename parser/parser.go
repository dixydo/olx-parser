package parser

import (
	"crypto/sha256"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"olx/models"

	"github.com/PuerkitoBio/goquery"
)

type Parser struct {
	client *http.Client
}

func NewParser() *Parser {
	return &Parser{
		client: &http.Client{},
	}
}

func (p *Parser) Parse(url string) ([]models.Ad, error) {
	doc, err := p.fetchPage(url)
	if err != nil {
		return nil, err
	}

	var ads []models.Ad

	doc.Find("[data-cy='l-card']").Each(func(i int, s *goquery.Selection) {
		title := strings.TrimSpace(s.Find("[data-cy='ad-card-title'] a h4").Text())
		location := strings.TrimSpace(s.Find("p[data-testid='location-date']").Text())
		priceText := strings.TrimSpace(s.Find("p[data-testid='ad-price']").Text())

		adURL, exists := s.Find("[data-cy='ad-card-title'] a").Attr("href")
		if !exists {
			adURL = ""
		} else if !strings.HasPrefix(adURL, "http") {
			adURL = "https://www.olx.ua" + adURL
		}

		// Generate unique ID based on URL
		externalID := generateExternalID(adURL)

		price, err := parsePrice(priceText)
		if err != nil {
			log.Printf("Price parsing error for ad '%s': %v", title, err)
			price = 0
		}

		if title != "" {
			ads = append(ads, models.Ad{
				ExternalID: externalID,
				Title:      title,
				Price:      price,
				Location:   location,
				URL:        adURL,
			})
		}
	})

	return ads, nil
}

func (p *Parser) fetchPage(url string) (*goquery.Document, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("request creation error: %w", err)
	}

	// Add User-Agent to look like a browser
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36")

	res, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("page fetching error: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode != 200 {
		return nil, fmt.Errorf("error status code: %d %s", res.StatusCode, res.Status)
	}

	doc, err := goquery.NewDocumentFromReader(res.Body)
	if err != nil {
		return nil, fmt.Errorf("document creation error: %w", err)
	}

	return doc, nil
}

func parsePrice(priceText string) (int, error) {
	if priceText == "" {
		return 0, nil
	}

	priceClean := strings.ReplaceAll(priceText, " ", "")
	re := regexp.MustCompile(`[0-9]+`)
	priceDigits := re.FindString(priceClean)

	if priceDigits == "" {
		return 0, nil
	}

	return strconv.Atoi(priceDigits)
}

func generateExternalID(url string) string {
	hash := sha256.Sum256([]byte(url))
	return fmt.Sprintf("%x", hash[:8])
}

// ParseWithPagination parses multiple pages with pagination
func (p *Parser) ParseWithPagination(baseURL string, maxPages int, delaySeconds int, locationFilter string) ([]models.Ad, error) {
	var allAds []models.Ad

	for page := 1; page <= maxPages; page++ {
		url := buildPageURL(baseURL, page)
		log.Printf("Parsing page %d/%d: %s", page, maxPages, url)

		ads, err := p.Parse(url)
		if err != nil {
			log.Printf("Page %d parsing error: %v", page, err)
			continue
		}

		if len(ads) == 0 {
			log.Printf("Page %d contains no ads, stopping parsing", page)
			break
		}

		// If location is specified - stop parsing after the first ad
		// where location doesn't match. Before that, add all previous ads from this page.
		if locationFilter != "" {
			lowerLoc := strings.ToLower(locationFilter)
			firstNonMatch := -1
			for i, a := range ads {
				if !strings.Contains(strings.ToLower(a.Location), lowerLoc) {
					firstNonMatch = i
					break
				}
			}

			if firstNonMatch == 0 {
				// First element doesn't match - stop parsing and don't add anything from this page
				log.Printf("On page %d first ad doesn't match location '%s', stopping parsing", page, locationFilter)
				break
			} else if firstNonMatch > 0 {
				// Add ads up to first non-match, then stop overall parsing
				allAds = append(allAds, ads[:firstNonMatch]...)
				log.Printf("Found %d ads on page %d (up to first non-matching)", firstNonMatch, page)
				break
			} else {
				// All ads on page match - add all
				allAds = append(allAds, ads...)
				log.Printf("Found %d ads on page %d", len(ads), page)
			}
		} else {
			allAds = append(allAds, ads...)
			log.Printf("Found %d ads on page %d", len(ads), page)
		}

		// Delay between requests (except last page)
		if page < maxPages && delaySeconds > 0 {
			time.Sleep(time.Duration(delaySeconds) * time.Second)
		}
	}

	return allAds, nil
}

func buildPageURL(baseURL string, page int) string {
	if page == 1 {
		return baseURL
	}

	// Check if URL already has parameters
	if strings.Contains(baseURL, "?") {
		return fmt.Sprintf("%s&page=%d", baseURL, page)
	}
	return fmt.Sprintf("%s?page=%d", baseURL, page)
}
