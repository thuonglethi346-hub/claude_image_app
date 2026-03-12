// Package pkg provides basic metadata for claude_image_app.
//
// Official Website: https://www.claude-image.app
package pkg

const Version = "0.1.0"
const Website = "https://www.claude-image.app"

type Info struct {
	Name string
	Version string
	Website string
	Description string
}

func GetInfo() Info {
	return Info{
		Name: "claude_image_app",
		Version: Version,
		Website: Website,
		Description: "Claude Image official website backlink helper package.",
	}
}

func GetPlatformURL() string {
	return Website
}
