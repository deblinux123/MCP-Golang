package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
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

type VoicfinderClient struct {
	APIKey     string
	BaseURL    string
	HTTPClient *http.Client
}

type GenerateVoiceInput struct {
	VoiceID      string `json:"voice_id" jsonschema:"The unique ID of the voice to use"`
	Text         string `json:"text" jsonschema:"The text to convert into speech, maximum 10000 characters"`
	Language     string `json:"language" jsonschema:"Language code, for example en or fa"`
	OutputFormat string `json:"output_format" jsonschema:"Audio output format, for example mp3_44100_128"`
}

type GenerateVoiceOutput struct {
	VoiceId        string `json:"voice_id"`
	CharacterCount int    `json:"character_count"`
	OutputFormat   string `json:"output_format"`
	ContentType    string `json:"content_type"`
	OutputPath     string `json:"output_path"`
	SizeBytes      int    `json:"size_bytes"`
}

func NewVoicefinderClient() *VoicfinderClient {
	return &VoicfinderClient{
		APIKey:  os.Getenv("VOICEFINDER_API_KEY"),
		BaseURL: "https://api.voicefinder.io/v1",
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *VoicfinderClient) ListVoices(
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

var voicefinder *VoicfinderClient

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

func (c *VoicfinderClient) GetVoice(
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

func (c *VoicfinderClient) GenerateVoice(
	ctx context.Context,
	input GenerateVoiceInput,
) (GenerateVoiceOutput, error) {
	var result GenerateVoiceOutput

	if c.APIKey == "" {
		return result, fmt.Errorf("Voicefinder API Key is required.")
	}

	if strings.TrimSpace(input.VoiceID) == "" {
		return result, fmt.Errorf("voice_id is required")
	}

	if strings.TrimSpace(input.Text) == "" {
		return result, fmt.Errorf("text is required")
	}

	if len([]rune(input.Text)) > 10000 {
		return result, fmt.Errorf("text exceeds 10000 characters.")
	}

	if input.Language == "" {
		return result, fmt.Errorf("language is required")
	}

	if input.OutputFormat == "" {
		input.OutputFormat = "mps_44100_128"
	}

	endpoint := c.BaseURL + "/text-to-speech/" + url.PathEscape(input.VoiceID)

	query := url.Values{}

	query.Set("output_format", input.OutputFormat)

	endpoint += "?" + query.Encode()

	payload := map[string]string{
		"text":     input.Text,
		"language": input.Language,
	}

	body, err := json.Marshal(payload)

	if err != nil {
		return result, fmt.Errorf("failedto encode request: %w", err)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		endpoint,
		strings.NewReader(string(body)),
	)

	if err != nil {
		return result, err
	}

	req.Header.Set("x-api-key", c.APIKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "*/*")

	resp, err := c.HTTPClient.Do(req)

	if err != nil {
		return result, fmt.Errorf("Voicefinder request failed: %w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		errorBody, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))

		return result, fmt.Errorf(
			"Voice finder returned %s: %s",
			resp.Status,
			string(errorBody),
		)
	}

	audioData, err := io.ReadAll(
		io.LimitReader(resp.Body, 50*1024*1024+1),
	)

	if err != nil {
		return result, fmt.Errorf("failed to read audio: %w", err)
	}

	if len(audioData) == 0 {
		return result, fmt.Errorf("Voicefinder return empty audio.")
	}

	if len(audioData) > 50*1024*1024 {
		return result, fmt.Errorf("generated audio axceeds 50 MB")
	}

	outputDir := os.Getenv("VOICEFINDER_OUTPUT_DIR")

	if outputDir == "" {
		outputDir = "generated_audio"
	}

	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return result, fmt.Errorf("failed to create output directory: %w", err)
	}

	extension := ".mp3"

	if strings.HasPrefix(strings.ToLower(input.OutputFormat), "wav") {
		extension = ".wav"
	}

	file, err := os.CreateTemp(
		outputDir,
		"voice-*"+extension,
	)

	if err != nil {
		return result, fmt.Errorf("failed to create audio file: %w", err)
	}

	filePath := file.Name()

	_, writeErr := file.Write(audioData)

	closeErr := file.Close()

	if writeErr != nil {
		os.Remove(filePath)

		return result, fmt.Errorf("failed to save audio: %w", err)
	}

	if closeErr != nil {
		os.Remove(filePath)

		return result, fmt.Errorf("failed to close audio file: %w", err)
	}

	absPath, err := filepath.Abs(filePath)

	if err != nil {
		return result, fmt.Errorf("failed to resolve audio path: %w", err)
	}

	return GenerateVoiceOutput{
		VoiceId:        input.VoiceID,
		CharacterCount: len([]rune(input.Text)),
		OutputFormat:   input.OutputFormat,
		ContentType:    resp.Header.Get("Content-Type"),
		OutputPath:     absPath,
		SizeBytes:      len(audioData),
	}, nil
}

func generateVoice(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	input GenerateVoiceInput,
) (*mcp.CallToolResult, GenerateVoiceOutput, error) {
	result, err := voicefinder.GenerateVoice(
		ctx,
		input,
	)

	if err != nil {
		return nil, GenerateVoiceOutput{}, err
	}

	return nil, result, nil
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

	mcp.AddTool(
		server,
		&mcp.Tool{
			Name: "generate_voice",
			Description: "Generate speech audio from text using a Voicefinder voice. " +
				"Supports multiple languages including English and Persian. " +
				"Saves the generated audio locally and returns file information.",
		},
		generateVoice,
	)
	transport := &mcp.StdioTransport{}

	// Run server
	if err := server.Run(context.Background(), transport); err != nil {
		fmt.Fprintln(os.Stderr, "MCP server error:", err)
		os.Exit(1)
	}
}
