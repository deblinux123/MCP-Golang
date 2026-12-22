package openalex

type Work struct {
	ID                    string           `json:"id"`
	DOI                   string           `json:"doi"`
	Title                 string           `json:"title"`
	PublicationYear       int              `json:"publication_year"`
	PublicationDate       string           `json:"publication_date"`
	Type                  string           `json:"type"`
	Language              string           `json:"language"`
	CitedByCount          int              `json:"cited_by_count"`
	Authorships           []Authorship     `json:"authorships"`
	OpenAccess            OpenAccess       `json:"open_access"`
	PrimaryLocation       *Location        `json:"primary_location"`
	AbstractInvertedIndex map[string][]int `json:"abstract_inverted_index"`
	Topics                []Topic          `json:"topics"`
	ReferencedWorks       []string         `json:"referenced_works"`
}

type Authorship struct {
	AuthorPosition string `json:"author_position"`
	Author         Author `json:"author"`
}

type Author struct {
	ID          string `json:"id"`
	DisplayName string `json:"display_name"`
	Orchid      string `json:"orchid"`
}

type OpenAccess struct {
	IsOA     bool   `json:"is_oa"`
	OAStatus string `json:"oa_status"`
	OAURL    string `json:"oa_url"`
}

type Location struct {
	LandingPageURL string `json:"landing_page_url"`
	PDFURL         string `json:"pdf_url"`
	IsOA           bool   `json:"is_oa"`
}

type Topic struct {
	ID          string  `json:"topic"`
	DisplayName string  `json:"display_name"`
	Score       float64 `json:"score"`
}
