package cmd

import (
	"encoding/json"
	"fmt"
	"log"
	urlpkg "net/url"
	"os"
	"regexp"
	"strconv"
	"strings"

	"olx/database"
	"olx/models"
	"olx/repository"
	"olx/service"

	"github.com/spf13/cobra"
)

var (
	svc *service.Service
)

func init() {
	// Database connection
	cfg := database.Config{
		Host:     getEnv("DB_HOST", "localhost"),
		Port:     getEnvInt("DB_PORT", 5432),
		User:     getEnv("DB_USER", "olx"),
		Password: getEnv("DB_PASSWORD", "olx"),
		DBName:   getEnv("DB_NAME", "olx"),
	}

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("Database connection error: %v", err)
	}

	if err := database.InitSchema(db); err != nil {
		log.Fatalf("Schema initialization error: %v", err)
	}

	filterRepo := repository.NewFilterRepository(db)
	adRepo := repository.NewAdRepository(db)
	svc = service.NewService(filterRepo, adRepo)
}

var rootCmd = &cobra.Command{
	Use:   "olx",
	Short: "OLX ads parser",
	Long:  `Application for parsing ads from OLX, storing in DB and managing search filters.`,
}

var addFilterCmd = &cobra.Command{
	Use:   "add-filter",
	Short: "Add a new search filter",
	Long:  `Adds a new search filter with specified parameters.`,
	Run: func(cmd *cobra.Command, args []string) {
		url, _ := cmd.Flags().GetString("url")
		keywordsStr, _ := cmd.Flags().GetString("keywords")
		location, _ := cmd.Flags().GetString("location")
		maxPages, _ := cmd.Flags().GetInt("max-pages")

		if url == "" {
			log.Fatal("Parameter --url is required")
		}

		var keywords []string
		if keywordsStr != "" {
			keywords = strings.Split(keywordsStr, ",")
			for i := range keywords {
				keywords[i] = strings.TrimSpace(keywords[i])
			}
		}

		// Derive a safe name from the URL if none provided
		u, parseErr := urlpkg.Parse(url)
		var nameFromURL string
		if parseErr == nil {
			// Extract search query from path (e.g., /q-MacBook-14-M2-Pro-16gb/)
			path := u.Path
			// Look for /q- pattern
			qIndex := strings.Index(path, "/q-")
			if qIndex >= 0 {
				// Extract text after /q-
				queryPart := path[qIndex+3:]
				// Remove trailing slash
				queryPart = strings.TrimSuffix(queryPart, "/")
				// Replace hyphens with spaces and convert to lowercase
				nameFromURL = strings.ToLower(strings.ReplaceAll(queryPart, "-", " "))
			} else {
				// Fallback to path-based name
				nameFromURL = strings.ToLower(strings.Trim(path, "/"))
				nameFromURL = strings.ReplaceAll(nameFromURL, "/", " ")
			}
		} else {
			nameFromURL = url
		}
		// Clean up: collapse multiple spaces
		re := regexp.MustCompile(`\s+`)
		nameFromURL = strings.TrimSpace(re.ReplaceAllString(nameFromURL, " "))

		filter := &models.Filter{
			Name:     nameFromURL,
			URL:      url,
			Keywords: keywords,
			Location: location,
			MaxPages: maxPages,
		}

		if rt, _ := cmd.Flags().GetInt("refresh-minutes"); rt > 0 {
			filter.RefreshTime = rt
		} else {
			filter.RefreshTime = 30
		}

		if err := svc.CreateFilter(filter); err != nil {
			log.Fatalf("Filter creation error: %v", err)
		}

		fmt.Printf("✓ Filter '%s' successfully created (ID: %d)\n", filter.Name, filter.ID)
	},
}

var listFiltersCmd = &cobra.Command{
	Use:   "list-filters",
	Short: "Show all saved filters",
	Run: func(cmd *cobra.Command, args []string) {
		filters, err := svc.ListFilters()
		if err != nil {
			log.Fatalf("Error getting filters: %v", err)
		}

		if len(filters) == 0 {
			fmt.Println("No saved filters")
			return
		}

		fmt.Printf("\nFound %d filter(s):\n\n", len(filters))
		for _, f := range filters {
			fmt.Printf("ID: %d\n", f.ID)
			fmt.Printf("Name: %s\n", f.Name)
			fmt.Printf("URL: %s\n", f.URL)
			fmt.Printf("Keywords: %s\n", strings.Join(f.Keywords, ", "))
			// Custom expression support removed; filters use Keywords only.
			if f.Location != "" {
				fmt.Printf("Location: %s\n", f.Location)
			}
			// Price fields removed from CLI; stored values (if any) are not shown.
			fmt.Printf("Max pages: %d\n", f.MaxPages)
			fmt.Printf("Refresh minutes: %d\n", f.RefreshTime)
			fmt.Printf("Last refreshed: %s\n", f.RefreshedAt.Format("2006-01-02 15:04:05"))
			fmt.Printf("Created: %s\n", f.CreatedAt.Format("2006-01-02 15:04:05"))
			fmt.Println("---")
		}
	},
}

var parseCmd = &cobra.Command{
	Use:   "parse [filter-name or filter-id]",
	Short: "Parse ads by filter",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		filterArg := args[0]

		var filter *models.Filter
		var err error

		// Try to find by ID
		if id, parseErr := strconv.Atoi(filterArg); parseErr == nil {
			filter, err = svc.GetFilter(id)
		}

		if err != nil {
			log.Fatalf("Filter not found: %v", err)
		}

		saved, err := svc.ParseAndSave(filter)
		if err != nil {
			log.Fatalf("Parsing error: %v", err)
		}

		fmt.Printf("✓ Saved %d new/updated ads for filter '%s'\n", saved, filter.Name)
	},
}

var showAdsCmd = &cobra.Command{
	Use:   "show-ads [filter-name or filter-id]",
	Short: "Show saved ads by filter",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		filterArg := args[0]
		limit, _ := cmd.Flags().GetInt("limit")
		jsonOutput, _ := cmd.Flags().GetBool("json")

		var filter *models.Filter
		var err error

		// Try to find by ID
		if id, parseErr := strconv.Atoi(filterArg); parseErr == nil {
			filter, err = svc.GetFilter(id)
		} else {
			filter, err = svc.GetFilterByName(filterArg)
		}

		if err != nil {
			log.Fatalf("Filter not found: %v", err)
		}

		ads, err := svc.GetAds(filter.ID, limit)
		if err != nil {
			log.Fatalf("Error getting ads: %v", err)
		}

		if len(ads) == 0 {
			fmt.Printf("No saved ads for filter '%s'\n", filter.Name)
			return
		}

		if jsonOutput {
			data, _ := json.MarshalIndent(ads, "", "  ")
			fmt.Println(string(data))
		} else {
			fmt.Printf("\nFound %d ads for filter '%s':\n\n", len(ads), filter.Name)
			for i, ad := range ads {
				fmt.Printf("%d. %s\n", i+1, ad.Title)
				fmt.Printf("   Price: %d UAH\n", ad.Price)
				fmt.Printf("   Location: %s\n", ad.Location)
				fmt.Printf("   URL: %s\n", ad.URL)
				fmt.Printf("   Parsed: %s\n", ad.ParsedAt.Format("2006-01-02 15:04:05"))
				fmt.Println()
			}
		}
	},
}

var deleteFilterCmd = &cobra.Command{
	Use:   "delete-filter [filter-id]",
	Short: "Delete a filter",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		id, err := strconv.Atoi(args[0])
		if err != nil {
			log.Fatal("Filter ID must be a number")
		}

		if err := svc.DeleteFilter(id); err != nil {
			log.Fatalf("Filter deletion error: %v", err)
		}

		fmt.Printf("✓ Filter with ID %d successfully deleted\n", id)
	},
}

func init() {
	// Flags for add-filter
	addFilterCmd.Flags().String("url", "", "OLX search page URL (required)")
	addFilterCmd.Flags().String("keywords", "", "Keywords separated by comma")
	addFilterCmd.Flags().String("location", "", "Location")
	addFilterCmd.Flags().Int("max-pages", 5, "Maximum number of pages to parse (default 5)")
	addFilterCmd.Flags().Int("refresh-minutes", 30, "How often to refresh this filter in minutes (required)")

	if err := addFilterCmd.MarkFlagRequired("refresh-minutes"); err != nil {
		log.Fatalf("Failed to mark flag required: %v", err)
	}

	// Flags for show-ads
	showAdsCmd.Flags().Int("limit", 50, "Maximum number of results")
	showAdsCmd.Flags().Bool("json", false, "Output in JSON format")

	rootCmd.AddCommand(addFilterCmd)
	rootCmd.AddCommand(listFiltersCmd)
	rootCmd.AddCommand(parseCmd)
	rootCmd.AddCommand(showAdsCmd)
	rootCmd.AddCommand(deleteFilterCmd)
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

func getEnvInt(key string, defaultVal int) int {
	if val := os.Getenv(key); val != "" {
		if i, err := strconv.Atoi(val); err == nil {
			return i
		}
	}
	return defaultVal
}
