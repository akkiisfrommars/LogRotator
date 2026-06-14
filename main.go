package main

import (
	"compress/gzip"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	defaultLogDir      = "."
	defaultMaxSizeMB   = 10 // MB
	defaultMaxAgeHours = 24 // Hours
)

type RotationPolicy struct {
	MaxSizeMB int
	MaxAgeHours int
}

func main() {
	logDir := defaultLogDir
	if len(os.Args) > 1 {
		logDir = os.Args[1]
	}

	policy := RotationPolicy{
		MaxSizeMB:   defaultMaxSizeMB,
		MaxAgeHours: defaultMaxAgeHours,
	}

	// Create log file if it doesn't exist
	logFilePath := filepath.Join(logDir, "app.log")
	if _, err := os.Stat(logFilePath); os.IsNotExist(err) {
		file, err := os.Create(logFilePath)
		if err != nil {
			log.Fatalf("Failed to create log file: %v", err)
		}
		file.Close()
	}

	// Set up logger to write to the log file
	logFile, err := os.OpenFile(logFilePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatalf("Failed to open log file: %v", err)
	}
	defer logFile.Close()

	// Use a multiwriter to also log to stdout
	multiWriter := io.MultiWriter(os.Stdout, logFile)
	logger := log.New(multiWriter, "", log.LstdFlags)

	// Start the log rotation goroutine
	go startLogRotation(logDir, policy, logger)

	// Simulate logging messages
	for i := 0; ; i++ {
		logger.Printf("Log message number %d", i)
		time.Sleep(2 * time.Second)
	}
}

func startLogRotation(logDir string, policy RotationPolicy, logger *log.Logger) {
	ticker := time.NewTicker(1 * time.Minute) // Check rotation every minute
	defer ticker.Stop()

	for range ticker.C {
		files, err := filepath.Glob(filepath.Join(logDir, "app.log.*"))
		if err != nil {
			logger.Printf("Error listing log files: %v", err)
			continue
		}

		// Check the current log file for size and age
		currentLogPath := filepath.Join(logDir, "app.log")
		checkAndRotate(currentLogPath, policy, logger)

		// Check existing rotated log files for age
		for _, filePath := range files {
			checkAndRotate(filePath, policy, logger)
		}
	}
}

func checkAndRotate(filePath string, policy RotationPolicy, logger *log.Logger) {
	fileInfo, err := os.Stat(filePath)
	if err != nil {
		logger.Printf("Error stating file %s: %v", filePath, err)
		return
	}

	// Check size rotation
	fileSizeMB := int(fileInfo.Size() / (1024 * 1024))
	if fileSizeMB >= policy.MaxSizeMB {
		if err := rotateLogFile(filePath, logger); err != nil {
			logger.Printf("Rotation failed for %s: %v", filePath, err)
		}
		return // Re-check after rotation
	}

	// Check age rotation
	modTime := fileInfo.ModTime()
	age := time.Since(modTime).Hours()
	if age >= float64(policy.MaxAgeHours) {
		if err := rotateLogFile(filePath, logger); err != nil {
			logger.Printf("Rotation failed for %s: %v", filePath, err)
		}
		return // Re-check after rotation
	}
}

func rotateLogFile(filePath string, logger *log.Logger) error {
	logger.Printf("Rotating log file: %s", filePath)

	// Close the current log file handle if it's the one being rotated
	// This is a simplification. In a real-world scenario, you'd need to manage file handles more carefully.
	// For this example, we assume the main logger's file handle is closed and reopened implicitly by OS or will be handled by defer in main.

	// Compress the old log file
	compressedPath := filePath + "." + strconv.FormatInt(time.Now().Unix(), 10) + ".gz"
	if err := compressFile(filePath, compressedPath); err != nil {
		return fmt.Errorf("failed to compress %s to %s: %w", filePath, compressedPath, err)
	}

	// Remove the original log file
	if err := os.Remove(filePath); err != nil {
		return fmt.Errorf("failed to remove original file %s: %w", filePath, err)
	}

	// Create a new empty log file
	newFile, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("failed to create new log file %s: %w", filePath, err)
	}
	newFile.Close()

	logger.Printf("Successfully rotated and compressed %s to %s", filePath, compressedPath)
	return nil
}

func compressFile(sourcePath, destPath string) error {
	sourceFile, err := os.Open(sourcePath)
	if err != nil {
		return fmt.Errorf("failed to open source file %s: %w", sourcePath, err)
	}
	destFile, err := os.Create(destPath)
	if err != nil {
		ssourceFile.Close()
		return fmt.Errorf("failed to create destination file %s: %w", destPath, err)
	}

	gzipWriter := gzip.NewWriter(destFile)

	_, err = io.Copy(gzipWriter, sourceFile)
	if err != nil {
		sourceFile.Close()
		destFile.Close()
		gzipWriter.Close()
		return fmt.Errorf("failed to copy data for compression: %w", err)
	}

	if err := gzipWriter.Close(); err != nil {
		sourceFile.Close()
		destFile.Close()
		return fmt.Errorf("failed to close gzip writer: %w", err)
	}

	ssourceFile.Close()
	destFile.Close()
	return nil
}
