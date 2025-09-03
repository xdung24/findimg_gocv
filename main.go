package main

import (
	"fmt"
	"image"
	"os"

	"gocv.io/x/gocv"
)

func compareImage(largeImagePath, smallImagePath string) (float32, image.Point, image.Point) {
	// Load large image
	largeImage := gocv.IMRead(largeImagePath, gocv.IMReadColor)
	if largeImage.Empty() {
		fmt.Printf("Error reading large image: %s\n", largeImagePath)
		return 0, image.Point{}, image.Point{}
	}
	defer largeImage.Close()

	// Load small image
	smallImage := gocv.IMRead(smallImagePath, gocv.IMReadColor)
	if smallImage.Empty() {
		fmt.Printf("Error reading small image: %s\n", smallImagePath)
		return 0, image.Point{}, image.Point{}
	}
	defer smallImage.Close()

	// Create result matrix
	result := gocv.NewMat()
	defer result.Close()

	// Perform template matching
	gocv.MatchTemplate(largeImage, smallImage, &result, gocv.TmCcoeffNormed, gocv.NewMat())

	// Find min and max locations
	_, maxVal, _, maxLoc := gocv.MinMaxLoc(result)

	// Calculate click point (center of the matched template)
	clickPoint := image.Point{
		X: maxLoc.X + smallImage.Cols()/2,
		Y: maxLoc.Y + smallImage.Rows()/2,
	}
	return maxVal, maxLoc, clickPoint
}

func main() {
	if len(os.Args) != 3 {
		fmt.Println("Usage: go run main.go <large_image_path> <small_image_path>")
		os.Exit(1)
	}

	largeImagePath := os.Args[1]
	smallImagePath := os.Args[2]

	maxVal, maxLoc, clickPoint := compareImage(largeImagePath, smallImagePath)

	fmt.Printf("%.4f %d %d %d %d\n", maxVal, maxLoc.X, maxLoc.Y, clickPoint.X, clickPoint.Y)
}
