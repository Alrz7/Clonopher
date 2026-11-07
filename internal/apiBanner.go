package internal

import (
	"fmt"
	"net"

	"github.com/charmbracelet/lipgloss"
)

type BannerConfig struct {
	Port    int
	LANHost string // Optional: manually specify the LAN IPv4 address.
}

func (b BannerConfig) RenderBanner() {
	purple := lipgloss.Color("#A78BFA")
	cyan := lipgloss.Color("#67E8F9")
	green := lipgloss.Color("#86EFAC")
	muted := lipgloss.Color("#9296A5")

	logoMark := lipgloss.NewStyle().
		Foreground(purple).
		Bold(true)

	brandStyle := lipgloss.NewStyle().
		Foreground(purple).
		Bold(true)

	labelStyle := lipgloss.NewStyle().
		Foreground(muted).
		Width(19)

	urlStyle := lipgloss.NewStyle().
		Foreground(cyan).
		Underline(true)

	// Terminal hyperlink (OSC 8).
	link := func(url string) string {
		return "\x1b]8;;" + url + "\x1b\\" +
			urlStyle.Render("↗ "+url) +
			"\x1b]8;;\x1b\\"
	}

	// Resolve the LAN address.
	host := b.LANHost
	if host == "" {
		host, _ = detectLANIPv4()
	}

	localURL := fmt.Sprintf("http://localhost:%d/", b.Port)

	brand := lipgloss.JoinHorizontal(
		lipgloss.Center,
		logoMark.Render("◆"),
		" ",
		brandStyle.Render("CLONOPHER"),
	)

	dashboardRow := lipgloss.JoinHorizontal(
		lipgloss.Left,
		labelStyle.Render("Open Dashboard"),
		link(localURL),
	)

	networkRow := ""
	if host != "" {
		networkURL := fmt.Sprintf("http://%s:%d/", host, b.Port)

		networkRow = lipgloss.JoinHorizontal(
			lipgloss.Left,
			labelStyle.Render("LAN Dashboard"),
			link(networkURL),
		)
	} else {
		networkRow = lipgloss.JoinHorizontal(
			lipgloss.Left,
			labelStyle.Render("LAN Dashboard"),
			lipgloss.NewStyle().Foreground(green).Render("Address unavailable"),
		)
	}

	content := lipgloss.JoinVertical(
		lipgloss.Left,
		brand,
		"",
		dashboardRow,
		networkRow,
	)

	fmt.Println()
	fmt.Println(content)
	fmt.Println()
}

func detectLANIPv4() (string, error) {
	// UDP Dial selects the outgoing interface without sending a packet.
	conn, err := net.Dial("udp4", "8.8.8.8:80")
	if err != nil {
		return "", err
	}
	defer conn.Close()

	addr, ok := conn.LocalAddr().(*net.UDPAddr)
	if !ok || addr.IP == nil || !addr.IP.IsPrivate() {
		return "", fmt.Errorf("no private LAN IPv4 address found")
	}

	return addr.IP.String(), nil
}
