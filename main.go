package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/polly"
	"github.com/aws/aws-sdk-go-v2/service/polly/types"
)

type VoiceConfig struct {
	Name     string
	Language string
	Gender   string
	ID       types.VoiceId
}

type PollyClient struct {
	client *polly.Client
}

// Popular voices with different languages and characteristics
var popularVoices = []VoiceConfig{
	{"Joanna", "English (US)", "Female", types.VoiceIdJoanna},
	{"Matthew", "English (US)", "Male", types.VoiceIdMatthew},
	{"Amy", "English (UK)", "Female", types.VoiceIdAmy},
	{"Brian", "English (UK)", "Male", types.VoiceIdBrian},
	{"Celine", "French", "Female", types.VoiceIdCeline},
	{"Marlene", "German", "Female", types.VoiceIdMarlene},
	{"Takumi", "Japanese", "Male", types.VoiceIdTakumi},
	{"Penelope", "Spanish (US)", "Female", types.VoiceIdPenelope},
}

// Demo texts for different scenarios
var demoTexts = map[string]string{
	"greeting":  "Hello! Welcome to our Amazon Polly text-to-speech demonstration. This is a professional-grade voice synthesis service.",
	"technical": "Amazon Polly is a cloud service that converts text into lifelike speech. It uses advanced deep learning technologies to synthesize natural sounding human speech.",
	"creative":  "Once upon a time, in a world where technology and magic intertwined, there lived a voice that could bring any text to life with remarkable clarity and emotion.",
}

func main() {
	fmt.Println("====================================================")
	fmt.Println("           Amazon Polly Text-to-Speech Demo")
	fmt.Println("====================================================")

	ctx := context.Background()

	pollyClient, err := initPollyClient(ctx)
	if err != nil {
		log.Fatalf("Error: Failed to initialize AWS client: %v\n", err)
	}

	displayVoices()

	// Process each demo text with different voices
	for scenario, text := range demoTexts {
		fmt.Printf("\nProcessing '%s' scenario...\n", scenario)

		var voice VoiceConfig
		switch scenario {
		case "greeting":
			voice = popularVoices[0] // Joanna
		case "technical":
			voice = popularVoices[1] // Matthew
		case "creative":
			voice = popularVoices[2] // Amy
		}

		err := pollyClient.synthesizeAndSave(ctx, text, voice, scenario)
		if err != nil {
			fmt.Printf("Error: Failed to synthesize '%s': %v\n", scenario, err)
		} else {
			fmt.Printf("Successfully created: %s_speech.mp3\n", scenario)
		}
	}
}

func initPollyClient(ctx context.Context) (*PollyClient, error) {
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to load AWS config: %w", err)
	}
	client := polly.NewFromConfig(cfg)

	return &PollyClient{client: client}, nil
}

func displayVoices() {
	fmt.Println("\nAvailable Voices:")
	for i, voice := range popularVoices {
		fmt.Printf("  %d. %s (%s) - %s\n", i+1, voice.Name, voice.Language, voice.Gender)
	}
	fmt.Println()
}

func (pc *PollyClient) synthesizeAndSave(ctx context.Context, text string, voice VoiceConfig, filename string) error {
	fmt.Printf("Synthesizing with %s voice...\n", voice.Name)

	input := &polly.SynthesizeSpeechInput{
		Text:         &text,
		OutputFormat: types.OutputFormatMp3,
		VoiceId:      voice.ID,
		Engine:       types.EngineNeural,    // Use neural engine for better quality
		SampleRate:   &[]string{"22050"}[0], // High quality sample rate
	}

	result, err := pc.client.SynthesizeSpeech(ctx, input)
	if err != nil {
		return fmt.Errorf("failed to synthesize speech: %w", err)
	}
	defer result.AudioStream.Close()

	outputDir := "output"
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	outputPath := filepath.Join(outputDir, fmt.Sprintf("%s_speech.mp3", filename))
	outputFile, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer outputFile.Close()

	// Copy audio data to file
	bytesWritten, err := io.Copy(outputFile, result.AudioStream)
	if err != nil {
		return fmt.Errorf("failed to write audio data: %w", err)
	}

	fmt.Printf("Saved %d bytes to %s\n", bytesWritten, outputPath)
	return nil
}
