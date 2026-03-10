package defaults

import (
	"os"
	"path/filepath"
	"runtime"
)

// DefaultFile represents a file that edo should track by default
type DefaultFile struct {
	Path        string
	Description string
	Platform    string // "all", "darwin", "linux", "windows"
}

// GetDefaults returns the list of default files to track for the current platform
func GetDefaults() []DefaultFile {
	home, _ := os.UserHomeDir()

	all := []DefaultFile{
		// Shell configs
		{filepath.Join(home, ".bashrc"), "Bash config", "all"},
		{filepath.Join(home, ".bash_profile"), "Bash profile", "all"},
		{filepath.Join(home, ".profile"), "Shell profile", "all"},
		{filepath.Join(home, ".zshrc"), "Zsh config", "all"},
		{filepath.Join(home, ".zshenv"), "Zsh environment", "all"},
		{filepath.Join(home, ".config", "fish", "config.fish"), "Fish config", "all"},

		// Git
		{filepath.Join(home, ".gitconfig"), "Git config", "all"},
		{filepath.Join(home, ".gitignore_global"), "Global gitignore", "all"},

		// SSH
		{filepath.Join(home, ".ssh", "config"), "SSH config", "all"},

		// Editor configs
		{filepath.Join(home, ".vimrc"), "Vim config", "all"},
		{filepath.Join(home, ".config", "nvim", "init.lua"), "Neovim config (Lua)", "all"},
		{filepath.Join(home, ".config", "nvim", "init.vim"), "Neovim config (Vim)", "all"},

		// Terminal multiplexers
		{filepath.Join(home, ".tmux.conf"), "Tmux config", "all"},
		{filepath.Join(home, ".config", "zellij", "config.kdl"), "Zellij config", "all"},

		// Starship
		{filepath.Join(home, ".config", "starship.toml"), "Starship prompt", "all"},

		// Alacritty
		{filepath.Join(home, ".config", "alacritty", "alacritty.toml"), "Alacritty config", "all"},

		// Wezterm
		{filepath.Join(home, ".wezterm.lua"), "Wezterm config", "all"},

		// macOS specific
		{filepath.Join(home, ".config", "karabiner", "karabiner.json"), "Karabiner config", "darwin"},
		{filepath.Join(home, ".config", "aerospace", "aerospace.toml"), "Aerospace config", "darwin"},
		{filepath.Join(home, ".config", "sketchybar", "sketchybarrc"), "SketchyBar config", "darwin"},

		// Unix shared (macOS + Linux)
		{"/etc/hosts", "Hosts file", "darwin"},
		{"/etc/hosts", "Hosts file", "linux"},
		{filepath.Join(home, ".config", "i3", "config"), "i3 config", "linux"},
		{filepath.Join(home, ".config", "sway", "config"), "Sway config", "linux"},
		{filepath.Join(home, ".config", "hypr", "hyprland.conf"), "Hyprland config", "linux"},
		{filepath.Join(home, ".config", "waybar", "config"), "Waybar config", "linux"},
		{filepath.Join(home, ".config", "rofi", "config.rasi"), "Rofi config", "linux"},
		{filepath.Join(home, ".Xresources"), "X resources", "linux"},
		{filepath.Join(home, ".xinitrc"), "X init", "linux"},

		// Windows specific - IIS / InetPub
		{`C:\inetpub\wwwroot\web.config`, "IIS web.config", "windows"},

		// Windows - PowerShell
		{filepath.Join(home, "Documents", "PowerShell", "Microsoft.PowerShell_profile.ps1"), "PowerShell 7 profile", "windows"},
		{filepath.Join(home, "Documents", "WindowsPowerShell", "Microsoft.PowerShell_profile.ps1"), "PowerShell 5 profile", "windows"},

		// Windows Terminal
		{filepath.Join(home, "AppData", "Local", "Packages", "Microsoft.WindowsTerminal_8wekyb3d8bbwe", "LocalState", "settings.json"), "Windows Terminal settings", "windows"},

		// Windows - hosts
		{`C:\Windows\System32\drivers\etc\hosts`, "Hosts file", "windows"},

		// Nix
		{filepath.Join(home, ".config", "nix", "nix.conf"), "Nix config", "all"},
		{filepath.Join(home, ".config", "nixpkgs", "config.nix"), "Nixpkgs config", "all"},
		{filepath.Join(home, ".config", "home-manager", "home.nix"), "Home Manager config", "all"},
		{filepath.Join(home, "flake.nix"), "Nix flake", "all"},

		// Docker
		{filepath.Join(home, ".docker", "config.json"), "Docker config", "all"},
	}

	platform := runtime.GOOS
	var result []DefaultFile

	for _, f := range all {
		if f.Platform == "all" || f.Platform == platform {
			result = append(result, f)
		}
	}

	return result
}

// ScanExisting returns only the default files that actually exist on disk
func ScanExisting() []DefaultFile {
	defaults := GetDefaults()
	var existing []DefaultFile

	for _, f := range defaults {
		if _, err := os.Stat(f.Path); err == nil {
			existing = append(existing, f)
		}
	}

	return existing
}
