package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
)

func getVideoAspectRatio(filePath string) (string, error) {
	command := exec.Command(
		"ffprobe",
		"-v",
		"error",
		"-print_format",
		"json",
		"-show_streams",
		filePath,
	)
	var output bytes.Buffer
	command.Stdout = &output
	err := command.Run()
	if err != nil {
		return "", err
	}
	var ratio struct {
		Streams []struct {
			Width  int `json:"width"`
			Height int `json:"height"`
		} `json:"streams"`
	}
	err = json.Unmarshal(output.Bytes(), &ratio)
	if err != nil {
		return "", err
	}
	if len(ratio.Streams) == 0 {
		return "", fmt.Errorf("ratio.Streams is empty")
	}
	if ratio.Streams[0].Width <= 0 || ratio.Streams[0].Height <= 0 {
		return "", fmt.Errorf("Stream width or height are negative or zero")
	}
	aspect := float64(ratio.Streams[0].Width) / float64(ratio.Streams[0].Height)
	switch {
	case aspect >= 1.76 && aspect < 1.79:
		return "16:9", nil
	case aspect >= 0.54 && aspect < 0.58:
		return "9:16", nil
	default:
		return "other", nil
	}
}
