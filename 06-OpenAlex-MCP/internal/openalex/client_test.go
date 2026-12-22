package openalex

import (
	"context"
	"testing"
	"time"
)

func TestSearchWorks(t *testing.T) {
	client := NewClient()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		60*time.Second,
	)
	defer cancel()

	result, err := client.SearchWorks(
		ctx,
		"artificial intelligence in education",
		3,
	)

	if err != nil {
		t.Fatalf("SearchWorks failed: %v", err)
	}

	if len(result.Results) == 0 {
		t.Fatal("expected at least one work")
	}

	for i, work := range result.Results {
		t.Logf("Work %d:", i+1)
		t.Logf("Title: %s", work.Title)
		t.Logf("ID: %s", work.ID)
		t.Logf("Year: %d", work.PublicationYear)
		t.Logf("Citations: %d", work.CitedByCount)
	}
}

func TestGetWork(t *testing.T) {
	client := NewClient()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		60*time.Second,
	)
	defer cancel()

	work, err := client.GetWork(
		ctx,
		"W4327518725",
	)

	if err != nil {
		t.Fatalf("GetWork failed: %v", err)
	}

	if work.ID == "" {
		t.Fatal("expected work ID")
	}

	t.Logf("Title: %s", work.Title)
	t.Logf("DOI: %s", work.DOI)
	t.Logf("Year: %d", work.PublicationYear)
	t.Logf("Type: %s", work.Type)
	t.Logf("Citations: %d", work.CitedByCount)

	t.Log("Authors:")

	for _, authorship := range work.Authorships {
		t.Logf(
			"- %s (%s)",
			authorship.Author.DisplayName,
			authorship.AuthorPosition,
		)
	}

	t.Logf("Open Access: %v", work.OpenAccess.IsOA)
	t.Logf("OA URL: %s", work.OpenAccess.OAURL)

	if work.PrimaryLocation != nil {
		t.Logf(
			"PDF: %s",
			work.PrimaryLocation.PDFURL,
		)
	}

	t.Logf("Topics: %d", len(work.Topics))
	t.Logf("References: %d", len(work.ReferencedWorks))
}

func TestGetCitingWorks(t *testing.T) {
	client := NewClient()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		60*time.Second,
	)
	defer cancel()

	result, err := client.GetCitingWorks(
		ctx,
		"W4327518725",
		5,
	)

	if err != nil {
		t.Fatalf("GetCitingWorks failed: %v", err)
	}

	if len(result.Results) == 0 {
		t.Fatal("expected citing works")
	}

	t.Logf("Total citing works: %d", result.Meta.Count)

	for i, work := range result.Results {
		t.Logf("Citing Work %d:", i+1)
		t.Logf("Title: %s", work.Title)
		t.Logf("ID: %s", work.ID)
		t.Logf("Year: %d", work.PublicationYear)
		t.Logf("Citations: %d", work.CitedByCount)
	}
}
