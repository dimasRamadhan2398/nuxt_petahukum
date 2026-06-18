package scraper

import (
	"log"
	"net/http"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"gorm.io/gorm"

	"petahukum-backend/database"
	"petahukum-backend/models"
)

func ScrapeArticles() error {
	url := "https://www.detik.com/search/searchall?query=hukum"

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")

	client := &http.Client{}
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode != 200 {
		log.Printf("status code error: %d %s", res.StatusCode, res.Status)
		return nil
	}

	doc, err := goquery.NewDocumentFromReader(res.Body)
	if err != nil {
		return err
	}

	var category models.LegalCategory
	if err := database.DB.Where("name = ?", "Legal News").First(&category).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			category = models.LegalCategory{Name: "Legal News", Description: "Scraped legal news"}
			database.DB.Create(&category)
		}
	}

	doc.Find("article").Each(func(i int, s *goquery.Selection) {
		if i >= 5 { // Limit to 5 for now
			return
		}

		aTag := s.Find("a").First()
		h2Tag := s.Find("h2").First()

		link, exists := aTag.Attr("href")
		title := strings.TrimSpace(h2Tag.Text())

		if exists && title != "" {
			var existing models.LegalArticle
			if err := database.DB.Where("source_url = ?", link).First(&existing).Error; err == gorm.ErrRecordNotFound {
				// We won't follow the link to scrape full content here to keep it simple, just save the summary
				summary := s.Find("p").Text()
				article := models.LegalArticle{
					Title:      title,
					Summary:    strings.TrimSpace(summary),
					Content:    "<p>Scraped content from: <a href='" + link + "'>" + link + "</a></p>",
					CategoryID: category.ID,
					SourceURL:  link,
					SourceSite: "Detik News",
					IsScraped:  true,
				}
				database.DB.Create(&article)
				log.Printf("Scraped article: %s", title)
			}
		}
	})

	return nil
}
