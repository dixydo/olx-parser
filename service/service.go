package service

import (
	"fmt"
	"log"
	"regexp"
	"strings"
	"time"

	"olx/models"
	"olx/parser"
	"olx/repository"
)

type Service struct {
	filterRepo *repository.FilterRepository
	adRepo     *repository.AdRepository
	parser     *parser.Parser
}

func NewService(filterRepo *repository.FilterRepository, adRepo *repository.AdRepository) *Service {
	return &Service{
		filterRepo: filterRepo,
		adRepo:     adRepo,
		parser:     parser.NewParser(),
	}
}

func (s *Service) CreateFilter(filter *models.Filter) error {
	return s.filterRepo.Create(filter)
}

func (s *Service) ListFilters() ([]models.Filter, error) {
	return s.filterRepo.List()
}

func (s *Service) GetFilter(id int) (*models.Filter, error) {
	return s.filterRepo.GetByID(id)
}

func (s *Service) GetFilterByName(name string) (*models.Filter, error) {
	return s.filterRepo.GetByName(name)
}

func (s *Service) DeleteFilter(id int) error {
	return s.filterRepo.Delete(id)
}

func (s *Service) ParseAndSave(filter *models.Filter) (int, error) {
	log.Printf("Parsing ads for filter '%s'...", filter.Name)

	// Use pagination if maxPages > 1
	var ads []models.Ad
	var err error

	// Hardcode pagination to 5 pages per request
	ads, err = s.parser.ParseWithPagination(filter.URL, 5, 3, filter.Location)

	if err != nil {
		return 0, fmt.Errorf("parsing error: %w", err)
	}

	log.Printf("Found %d ads", len(ads))

	// Filter ads by criteria
	filteredAds := s.filterAds(ads, filter)
	log.Printf("After filtering %d ads remain", len(filteredAds))

	// Save to DB with duplicate checking
	saved := 0
	skipped := 0
	for _, ad := range filteredAds {
		ad.FilterID = filter.ID

		exists, err := s.adRepo.Exists(ad.FilterID, ad.ExternalID)
		if err != nil {
			log.Printf("Error checking ad '%s': %v", ad.Title, err)
			continue
		}
		if exists {
			skipped++
			log.Printf("Skipped duplicate: %s (%s)", ad.Title, ad.ExternalID)
			continue
		}

		err = s.adRepo.Create(&ad)
		if err != nil {
			// If insert returns ErrDuplicate (race condition), log and skip
			if err == repository.ErrDuplicate {
				skipped++
				log.Printf("Skipped duplicate on insert: %s (%s)", ad.Title, ad.ExternalID)
				continue
			}
			log.Printf("Error saving ad '%s': %v", ad.Title, err)
			continue
		}
		saved++
	}

	log.Printf("Saved %d ads, skipped %d duplicates", saved, skipped)
	return saved, nil
}

func (s *Service) GetAds(filterID int, limit int) ([]models.Ad, error) {
	return s.adRepo.GetByFilterID(filterID, limit)
}

// CheckFilterAndLog parses a single filter, saves new ads and writes new ad entries to provided logger.
func (s *Service) CheckFilterAndLog(filter *models.Filter, logger *log.Logger) (int, error) {
	log.Printf("Checking filter '%s' (ID=%d)...", filter.Name, filter.ID)

	ads, err := s.parser.ParseWithPagination(filter.URL, filter.MaxPages, 3, filter.Location)
	if err != nil {
		return 0, fmt.Errorf("parsing error: %w", err)
	}

	filteredAds := s.filterAds(ads, filter)

	saved := 0
	for _, ad := range filteredAds {
		ad.FilterID = filter.ID

		exists, err := s.adRepo.Exists(ad.FilterID, ad.ExternalID)
		if err != nil {
			log.Printf("Error checking ad existence '%s': %v", ad.ExternalID, err)
			continue
		}
		if exists {
			continue
		}

		if err := s.adRepo.Create(&ad); err != nil {
			if err == repository.ErrDuplicate {
				continue
			}
			log.Printf("Error saving ad '%s': %v", ad.Title, err)
			continue
		}

		saved++
		if logger != nil {
			logger.Printf("%s | filter_id=%d | filter_name=%s | external_id=%s | title=%s | url=%s\n",
				time.Now().Format("2006-01-02 15:04:05"), filter.ID, filter.Name, ad.ExternalID, ad.Title, ad.URL)
		}
	}

	// Update refreshed_at timestamp
	if err := s.filterRepo.UpdateRefreshedAt(filter.ID); err != nil {
		log.Printf("Failed to update refreshed_at for filter %d: %v", filter.ID, err)
	}

	return saved, nil
}

func (s *Service) filterAds(ads []models.Ad, filter *models.Filter) []models.Ad {
	// Price and location are filtered on OLX side through URL,
	// so here we only apply keyword filtering.
	var filtered []models.Ad

	// Use only Keywords: if Keywords are specified — select ads
	// that contain ALL keywords in title. If Keywords are not specified — take all ads.
	if len(filter.Keywords) > 0 {
		for _, ad := range ads {
			if s.containsAllKeywords(ad.Title, filter.Keywords) {
				filtered = append(filtered, ad)
			}
		}
	} else {
		filtered = append(filtered, ads...)
	}

	return filtered
}

// (removed helper: containsKeyword/containsAnyKeyword — filtering uses containsAllKeywords only)

// containsAllKeywords returns true only if ALL words are present in the title
func (s *Service) containsAllKeywords(title string, keywords []string) bool {
	titleNorm := normalizeText(title)
	for _, keyword := range keywords {
		k := strings.TrimSpace(keyword)
		if k == "" {
			continue
		}
		if !strings.Contains(titleNorm, normalizeText(k)) {
			return false
		}
	}
	return true
}

// Note: Custom expression support removed — filtering uses only Keywords.
func contains(slice []string, val string) bool {
	for _, s := range slice {
		if s == val {
			return true
		}
	}
	return false
}

// normalizeText converts string to lowercase, replaces smart quotes/primes,
// removes unwanted characters and compresses spaces — for reliable substring search.
func normalizeText(s string) string {
	s = strings.ToLower(s)
	replacer := strings.NewReplacer(
		"’", "'", "‘", "'", "“", "\"", "”", "\"",
		"″", "\"", "‶", "\"", "′", "'", "´", "'",
		"—", "-", "–", "-", "\u00A0", " ", "\t", " ", "\n", " ", "\r", " ",
	)
	s = replacer.Replace(s)
	// remove any character that is not a-z, 0-9 or whitespace
	reg := regexp.MustCompile(`[^a-z0-9\s]+`)
	s = reg.ReplaceAllString(s, " ")
	// collapse multiple spaces
	s = strings.Join(strings.Fields(s), " ")
	return s
}
