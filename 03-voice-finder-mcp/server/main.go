package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type VoiceLabels struct {
	Gender      string `json:"gender"`
	Age         string `json:"age"`
	Language    string `json:"language"`
	UseCase     string `json:"use_case"`
	Descriptive string `json:"descriptive"`
}

type VoiceSettings struct {
	Stability       float64 `json:"stability"`
	SimilarityBoost float64 `json:"similarity_boost"`
	Style           float64 `json:"style"`
	UseSpeakerBoost bool    `json:"use_speaker_boost"`
	Speed           float64 `json:"speed"`
}

type VerifiedLanguage struct {
	Language   string `json:"language"`
	ModelID    string `json:"model_id"`
	PreviewURL string `json:"preview_url"`
}

type Voice struct {
	VoiceID           string             `json:"voice_id"`
	Name              string             `json:"name"`
	Language          string             `json:"language"`
	Gender            string             `json:"gender"`
	AgeRange          string             `json:"age_range"`
	AvatarURL         *string            `json:"avatar_url"`
	CostMultiplier    float64            `json:"cost_multiplier"`
	Languages         []string           `json:"languages"`
	Samples           []VoiceSample      `json:"samples"`
	Styles            []VoiceStyle       `json:"styles"`
	PreviewURL        string             `json:"preview_url"`
	Labels            VoiceLabels        `json:"labels"`
	Category          string             `json:"category"`
	VerifiedLanguages []VerifiedLanguage `json:"verified_languages"`
	AvailableForTiers []string           `json:"available_for_tiers"`
	Settings          VoiceSettings      `json:"settings"`
}

type VoiceSample struct {
	URL   string `json:"url"`
	Title string `json:"title"`
}

type VoiceStyle struct {
	StyleID   string `json:"style_id"`
	Name      string `json:"name"`
	ISDefault bool   `json:"is_default"`
}

type VoiceFinderResponse struct {
	Voices     []Voice `json:"voices"`
	HasMore    bool    `json:"has_more"`
	TotalCount int     `json:"total_count"`
}

type VoicfincerClient struct {
	APIKey     string
	BaseURL    string
	HTTPClient *http.Client
}

func NewVoicefinderClient() *VoicfincerClient {
	return &VoicfincerClient{
		APIKey:  os.Getenv("VOICEFINDER_API_KEY"),
		BaseURL: "https://api.voicefinder.io/v1",
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *VoicfincerClient) ListVoices(
	ctx context.Context,
) ([]Voice, error) {

	if c.APIKey == "" {
		return nil, fmt.Errorf("Voicefinder api key is not set")
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		c.BaseURL+"/voices",
		nil,
	)

	if err != nil {
		return nil, err
	}

	req.Header.Set("x-api-key", c.APIKey)
	req.Header.Set("Accept", "application/json")

	resp, err := c.HTTPClient.Do(req)

	if err != nil {
		return nil, fmt.Errorf("Voicefinder request failed: %w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Voicefinder returned status: %s", resp.Status)
	}

	var result VoiceFinderResponse

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode repsponse: %w", err)
	}

	return result.Voices, nil
}

type ListVoicesInput struct {
	Language string `json:"language" jsonschema:"Filter by language code or name, for example fa or English"`
	Gender   string `json:"gender" jsonschema:"Filter by gender, for example male or female"`
	Limit    int    `json:"limit" jsonschema:"Maximum number of voices to return; 0 means no limit"`
}

type GetVoiceInput struct {
	VoiceID string `json:"voice_id" jsonschema:"The unique ID of the voice to retrieve"`
}

var voicefinder *VoicfincerClient

func listVoices(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	input ListVoicesInput,
) (*mcp.CallToolResult, []Voice, error) {

	voices, err := voicefinder.ListVoices(ctx)
	if err != nil {
		return nil, nil, err
	}

	filtered := make([]Voice, 0)

	for _, voice := range voices {
		if input.Language != "" {
			matched := strings.EqualFold(voice.Language, input.Language)

			for _, lang := range voice.Languages {
				if strings.EqualFold(lang, input.Language) {
					matched = true
					break
				}
			}

			if !matched {
				continue
			}
		}

		if input.Gender != "" &&
			!strings.EqualFold(voice.Gender, input.Gender) {
			continue
		}

		filtered = append(filtered, voice)

		if input.Limit > 0 && len(filtered) >= input.Limit {
			break
		}
	}

	return nil, filtered, nil
}

func (c *VoicfincerClient) GetVoice(
	ctx context.Context,
	voiceID string,
) (Voice, error) {
	if c.APIKey == "" {
		return Voice{}, fmt.Errorf("Voicefinder api key is not set")
	}

	if voiceID == "" {
		return Voice{}, fmt.Errorf("Voice id is required")
	}

	url := c.BaseURL + "/voices/" + voiceID

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		url,
		nil,
	)

	if err != nil {
		return Voice{}, err
	}

	req.Header.Set("x-api-key", c.APIKey)
	req.Header.Set("Accept", "application/json")

	resp, err := c.HTTPClient.Do(req)

	if err != nil {
		return Voice{}, fmt.Errorf("Voicefinder request failed: %w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Voice{}, fmt.Errorf(
			"Voicefinder returned status: %s",
			resp.Status,
		)
	}

	var result Voice

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return Voice{}, fmt.Errorf("failed to decode response: %w", err)
	}

	return result, nil
}

func getVoice(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	input GetVoiceInput,
) (*mcp.CallToolResult, *Voice, error) {
	if input.VoiceID == "" {
		return nil, nil, fmt.Errorf("voice id is required")
	}

	voice, err := voicefinder.GetVoice(ctx, input.VoiceID)

	if err != nil {
		return nil, nil, err
	}

	return nil, &voice, nil
}

func main() {

	// Create MCP server
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "Voicefinder-MCP",
		Version: "1.0.0",
	}, nil)

	voicefinder = NewVoicefinderClient()
	// Register tools
	mcp.AddTool(
		server,
		&mcp.Tool{
			Name:        "list_voices",
			Description: "List available Voicefinder voices with optional language and gender filters",
		},
		listVoices,
	)

	mcp.AddTool(
		server,
		&mcp.Tool{
			Name:        "get_voice",
			Description: "Get detailed information about a voice using its voice_id",
		}, getVoice,
	)

	transport := &mcp.StdioTransport{}

	// Run server
	if err := server.Run(context.Background(), transport); err != nil {
		fmt.Fprintln(os.Stderr, "MCP server error:", err)
		os.Exit(1)
	}
}
