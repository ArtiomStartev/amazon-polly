# Amazon Polly Text-to-Speech Demo

A simple and clean Go application that demonstrates Amazon Polly's text-to-speech capabilities.

## Features

- **8 Different Voices**: Joanna, Matthew, Amy, Brian, Celine, Marlene, Takumi, and Penelope
- **Multiple Languages**: English (US/UK), French, German, Japanese, and Spanish
- **High-Quality Audio**: Uses Neural engine with 22.05 kHz sample rate
- **Multiple Scenarios**: Automatically generates demo files for different use cases
- **Clean Output**: Organizes MP3 files in an `output/` directory

## Prerequisites

1. **AWS Account**: You need an AWS account with Polly access
2. **AWS Credentials**: Configure your AWS credentials using one of these methods:
   ```bash
   # Option 1: AWS CLI
   aws configure
   
   # Option 2: Environment variables
   export AWS_ACCESS_KEY_ID=your_access_key
   export AWS_SECRET_ACCESS_KEY=your_secret_key
   export AWS_DEFAULT_REGION=us-east-1
   ```

## Installation & Usage

1. **Clone or navigate to the project directory**:
   ```bash
   cd amazon-polly
   ```

2. **Install dependencies**:
   ```bash
   go mod tidy
   ```

3. **Run the application**:
   ```bash
   go run main.go
   ```

## What It Does

The application will:
1. Initialize AWS Polly client
2. Display available voices
3. Generate 3 different MP3 files:
   - `greeting_speech.mp3` - Welcome message (Joanna's voice)
   - `technical_speech.mp3` - Technical explanation (Matthew's voice)
   - `creative_speech.mp3` - Creative storytelling (Amy's voice)

## Output

All generated MP3 files will be saved in the `output/` directory.

Enjoy experimenting with Amazon Polly! 🎙️
