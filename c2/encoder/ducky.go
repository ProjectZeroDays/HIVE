// Package encoder implements Ducky Script encoding for Hak5 Rubber Ducky
// and O.MG (Oh My Gigabyte) cable implants.
// Converts human-readable Ducky Script into binary inject.bin format.
package encoder

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
)

// KeyCode represents a USB HID keycode
type KeyCode struct {
	UsageID  byte
	Modifier byte
}

// KeyMap maps Ducky Script key names to HID usage IDs
var KeyMap = map[string]KeyCode{
	// Modifiers
	"CTRL":    {0x00, 0x01},
	"CONTROL": {0x00, 0x01},
	"SHIFT":   {0x00, 0x02},
	"ALT":     {0x00, 0x04},
	"GUI":     {0x00, 0x08},
	"WINDOWS": {0x00, 0x08},
	"COMMAND": {0x00, 0x08},
	// Keys
	"ENTER":       {0x28, 0x00},
	"RETURN":      {0x28, 0x00},
	"ESC":         {0x29, 0x00},
	"ESCAPE":      {0x29, 0x00},
	"BACKSPACE":   {0x2A, 0x00},
	"TAB":         {0x2B, 0x00},
	"SPACE":       {0x2C, 0x00},
	"MINUS":       {0x2D, 0x00},
	"EQUAL":       {0x2E, 0x00},
	"BRACELEFT":   {0x2F, 0x00},
	"BRACERIGHT":  {0x30, 0x00},
	"BACKSLASH":   {0x31, 0x00},
	"SEMICOLON":   {0x33, 0x00},
	"APOSTROPHE":  {0x34, 0x00},
	"GRAVE":       {0x35, 0x00},
	"COMMA":       {0x36, 0x00},
	"PERIOD":      {0x37, 0x00},
	"SLASH":       {0x38, 0x00},
	"CAPSLOCK":    {0x39, 0x00},
	"F1":          {0x3A, 0x00},
	"F2":          {0x3B, 0x00},
	"F3":          {0x3C, 0x00},
	"F4":          {0x3D, 0x00},
	"F5":          {0x3E, 0x00},
	"F6":          {0x3F, 0x00},
	"F7":          {0x40, 0x00},
	"F8":          {0x41, 0x00},
	"F9":          {0x42, 0x00},
	"F10":         {0x43, 0x00},
	"F11":         {0x44, 0x00},
	"F12":         {0x45, 0x00},
	"PRINTSCREEN": {0x46, 0x00},
	"SCROLLLOCK":  {0x47, 0x00},
	"PAUSE":       {0x48, 0x00},
	"INSERT":      {0x49, 0x00},
	"HOME":        {0x4A, 0x00},
	"PAGEUP":      {0x4B, 0x00},
	"DELETE":      {0x4C, 0x00},
	"END":         {0x4D, 0x00},
	"PAGEDOWN":    {0x4E, 0x00},
	"RIGHT":       {0x4F, 0x00},
	"LEFT":        {0x50, 0x00},
	"DOWN":        {0x51, 0x00},
	"UP":          {0x52, 0x00},
	// Numpad
	"NUMLOCK": {0x53, 0x00},
	"KP0":     {0x59, 0x00},
	"KP1":     {0x5A, 0x00},
	"KP2":     {0x5B, 0x00},
	"KP3":     {0x5C, 0x00},
	"KP4":     {0x5D, 0x00},
	"KP5":     {0x5E, 0x00},
	"KP6":     {0x5F, 0x00},
	"KP7":     {0x60, 0x00},
	"KP8":     {0x61, 0x00},
	"KP9":     {0x62, 0x00},
	"KPDOT":   {0x63, 0x00},
}

// LetterKeyMap maps ASCII characters to HID usage IDs (without shift)
var LetterKeyMap = map[byte]KeyCode{
	'a': {0x04, 0x00}, 'b': {0x05, 0x00}, 'c': {0x06, 0x00},
	'd': {0x07, 0x00}, 'e': {0x08, 0x00}, 'f': {0x09, 0x00},
	'g': {0x0A, 0x00}, 'h': {0x0B, 0x00}, 'i': {0x0C, 0x00},
	'j': {0x0D, 0x00}, 'k': {0x0E, 0x00}, 'l': {0x0F, 0x00},
	'm': {0x10, 0x00}, 'n': {0x11, 0x00}, 'o': {0x12, 0x00},
	'p': {0x13, 0x00}, 'q': {0x14, 0x00}, 'r': {0x15, 0x00},
	's': {0x16, 0x00}, 't': {0x17, 0x00}, 'u': {0x18, 0x00},
	'v': {0x19, 0x00}, 'w': {0x1A, 0x00}, 'x': {0x1B, 0x00},
	'y': {0x1C, 0x00}, 'z': {0x1D, 0x00},
	'1': {0x1E, 0x00}, '2': {0x1F, 0x00}, '3': {0x20, 0x00},
	'4': {0x21, 0x00}, '5': {0x22, 0x00}, '6': {0x23, 0x00},
	'7': {0x24, 0x00}, '8': {0x25, 0x00}, '9': {0x26, 0x00},
	'0': {0x27, 0x00},
}

// ShiftedKeyMap maps characters that require shift
var ShiftedKeyMap = map[byte]KeyCode{
	'A': {0x04, 0x02}, 'B': {0x05, 0x02}, 'C': {0x06, 0x02},
	'D': {0x07, 0x02}, 'E': {0x08, 0x02}, 'F': {0x09, 0x02},
	'G': {0x0A, 0x02}, 'H': {0x0B, 0x02}, 'I': {0x0C, 0x02},
	'J': {0x0D, 0x02}, 'K': {0x0E, 0x02}, 'L': {0x0F, 0x02},
	'M': {0x10, 0x02}, 'N': {0x11, 0x02}, 'O': {0x12, 0x02},
	'P': {0x13, 0x02}, 'Q': {0x14, 0x02}, 'R': {0x15, 0x02},
	'S': {0x16, 0x02}, 'T': {0x17, 0x02}, 'U': {0x18, 0x02},
	'V': {0x19, 0x02}, 'W': {0x1A, 0x02}, 'X': {0x1B, 0x02},
	'Y': {0x1C, 0x02}, 'Z': {0x1D, 0x02},
	'!': {0x1E, 0x02}, '@': {0x1F, 0x02}, '#': {0x20, 0x02},
	'$': {0x21, 0x02}, '%': {0x22, 0x02}, '^': {0x23, 0x02},
	'&': {0x24, 0x02}, '*': {0x25, 0x02}, '(': {0x26, 0x02},
	')': {0x27, 0x02}, '_': {0x2D, 0x02}, '+': {0x2E, 0x02},
	'{': {0x2F, 0x02}, '}': {0x30, 0x02}, '|': {0x31, 0x02},
	':': {0x33, 0x02}, '"': {0x34, 0x02}, '~': {0x35, 0x02},
	'<': {0x36, 0x02}, '>': {0x37, 0x02}, '?': {0x38, 0x02},
	' ': {0x2C, 0x00}, '\n': {0x28, 0x00},
}

// Report represents a USB HID keyboard report (8 bytes)
type Report [8]byte

// DuckyScriptParser parses Ducky Script source
type DuckyScriptParser struct {
	lines    []string
	position int
}

// NewParser creates a new DuckyScript parser
func NewParser(source string) *DuckyScriptParser {
	lines := strings.Split(source, "\n")
	return &DuckyScriptParser{lines: lines, position: 0}
}

// Parse converts Ducky Script source to binary HID reports
func (p *DuckyScriptParser) Parse() ([]Report, error) {
	var reports []Report

	for p.position < len(p.lines) {
		line := p.lines[p.position]
		p.position++

		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "//") || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.Fields(line)
		if len(parts) == 0 {
			continue
		}

		command := strings.ToUpper(parts[0])

		switch command {
		case "REM":
			// Comment - skip
		case "DELAY":
			if len(parts) > 1 {
				ms, err := strconv.Atoi(parts[1])
				if err == nil {
					reports = append(reports, p.delayReports(ms)...)
				}
			}
		case "STRING":
			str := strings.Join(parts[1:], " ")
			reports = append(reports, p.stringReports(str)...)
		case "PRINT":
			str := strings.Join(parts[1:], " ")
			reports = append(reports, p.stringReports(str)...)
		case "DEFAULTDELAY":
			// Not implemented for basic encoder
		case "REPEAT":
			// Repeat last command - simplified
		default:
			// Check if it's a key combination
			keyReports := p.parseKeyCommand(parts)
			if len(keyReports) > 0 {
				reports = append(reports, keyReports...)
			}
		}
	}

	return reports, nil
}

func (p *DuckyScriptParser) delayReports(ms int) []Report {
	var reports []Report
	// Generate empty reports for delay duration
	// Each report represents ~8ms at 125Hz polling
	numReports := ms / 8
	if numReports == 0 {
		numReports = 1
	}
	for i := 0; i < numReports; i++ {
		reports = append(reports, Report{})
	}
	return reports
}

func (p *DuckyScriptParser) stringReports(str string) []Report {
	var reports []Report

	for _, ch := range str {
		byteCh := byte(ch)

		// Check shifted map first
		if key, ok := ShiftedKeyMap[byteCh]; ok {
			reports = append(reports, Report{1: key.Modifier, 2: key.UsageID})
			reports = append(reports, Report{}) // Release
			continue
		}

		// Check regular letter map
		if key, ok := LetterKeyMap[byteCh]; ok {
			reports = append(reports, Report{1: key.Modifier, 2: key.UsageID})
			reports = append(reports, Report{}) // Release
			continue
		}

		// Unknown character - skip
	}

	return reports
}

func (p *DuckyScriptParser) parseKeyCommand(parts []string) []Report {
	var reports []Report

	var modifier byte
	var usageID byte

	for _, part := range parts {
		upper := strings.ToUpper(part)

		// Check for WINDOWS / GUI / COMMAND aliases
		if upper == "WINDOWS" || upper == "COMMAND" {
			upper = "GUI"
		}

		if key, ok := KeyMap[upper]; ok {
			if key.Modifier != 0 {
				modifier |= key.Modifier
			} else {
				usageID = key.UsageID
			}
		}
	}

	if usageID != 0 || modifier != 0 {
		reports = append(reports, Report{1: modifier, 2: usageID})
		reports = append(reports, Report{}) // Release all keys
	}

	return reports
}

// EncodeFile reads a Ducky Script file and writes binary inject.bin
func EncodeFile(inputPath, outputPath string) error {
	inputFile, err := os.Open(inputPath)
	if err != nil {
		return fmt.Errorf("failed to open input file: %w", err)
	}
	defer inputFile.Close()

	source, err := io.ReadAll(inputFile)
	if err != nil {
		return fmt.Errorf("failed to read input file: %w", err)
	}

	parser := NewParser(string(source))
	reports, err := parser.Parse()
	if err != nil {
		return fmt.Errorf("failed to parse script: %w", err)
	}

	outputFile, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer outputFile.Close()

	writer := bufio.NewWriter(outputFile)

	// Write HID report header (magic + version)
	writer.Write([]byte{'D', 'U', 'C', 'K'})
	binary.Write(writer, binary.LittleEndian, uint32(1)) // Version

	// Write reports
	for _, report := range reports {
		writer.Write(report[:])
	}

	// Write end marker
	writer.Write([]byte{0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF})

	return writer.Flush()
}

// DecodeFile reads a binary inject.bin and outputs Ducky Script
func DecodeFile(inputPath string) (string, error) {
	inputFile, err := os.Open(inputPath)
	if err != nil {
		return "", fmt.Errorf("failed to open input file: %w", err)
	}
	defer inputFile.Close()

	data, err := io.ReadAll(inputFile)
	if err != nil {
		return "", fmt.Errorf("failed to read input file: %w", err)
	}

	// Skip header (8 bytes)
	if len(data) < 8 {
		return "", fmt.Errorf("file too short")
	}

	var script strings.Builder
	i := 8

	for i+8 <= len(data) {
		report := Report{}
		copy(report[:], data[i:i+8])
		i += 8

		// End marker
		if report[0] == 0xFF && report[1] == 0xFF && report[2] == 0xFF && report[3] == 0xFF &&
			report[4] == 0xFF && report[5] == 0xFF && report[6] == 0xFF && report[7] == 0xFF {
			break
		}

		// Empty report (delay or key release)
		if report[0] == 0 && report[1] == 0 && report[2] == 0 && report[3] == 0 &&
			report[4] == 0 && report[5] == 0 && report[6] == 0 && report[7] == 0 {
			script.WriteString("DELAY 20\n")
			continue
		}

		modifier := report[1]
		usageID := report[2]

		if modifier == 0 && usageID == 0 {
			continue
		}

		// Convert usage ID back to key name
		keyName := usageIDToKeyName(usageID)
		modName := modifierToKeyName(modifier)

		if modName != "" && keyName != "" {
			script.WriteString(fmt.Sprintf("%s %s\n", modName, keyName))
		} else if keyName != "" {
			script.WriteString(fmt.Sprintf("%s\n", keyName))
		} else if modName != "" {
			script.WriteString(fmt.Sprintf("%s\n", modName))
		}
	}

	return script.String(), nil
}

func usageIDToKeyName(id byte) string {
	for name, key := range KeyMap {
		if key.UsageID == id && key.Modifier == 0 {
			return name
		}
	}
	for ch, key := range LetterKeyMap {
		if key.UsageID == id {
			return string(ch)
		}
	}
	return fmt.Sprintf("UNKNOWN_%d", id)
}

func modifierToKeyName(mod byte) string {
	var mods []string
	if mod&0x01 != 0 {
		mods = append(mods, "CTRL")
	}
	if mod&0x02 != 0 {
		mods = append(mods, "SHIFT")
	}
	if mod&0x04 != 0 {
		mods = append(mods, "ALT")
	}
	if mod&0x08 != 0 {
		mods = append(mods, "GUI")
	}
	return strings.Join(mods, "-")
}

// Variable substitution for Ducky Script
var variablePattern = regexp.MustCompile(`\$\{(\w+)\}`)

// SubstituteVariables replaces ${VAR} with values from env map
func SubstituteVariables(script string, env map[string]string) string {
	return variablePattern.ReplaceAllStringFunc(script, func(match string) string {
		varName := match[2 : len(match)-1]
		if val, ok := env[varName]; ok {
			return val
		}
		return match
	})
}

// TimeDelay converts human-readable delay to milliseconds
func TimeDelay(delayStr string) (int, error) {
	delayStr = strings.TrimSpace(delayStr)

	if strings.HasSuffix(delayStr, "ms") {
		return strconv.Atoi(strings.TrimSuffix(delayStr, "ms"))
	}
	if strings.HasSuffix(delayStr, "s") {
		secs, err := strconv.Atoi(strings.TrimSuffix(delayStr, "s"))
		if err != nil {
			return 0, err
		}
		return secs * 1000, nil
	}
	if strings.HasSuffix(delayStr, "m") {
		mins, err := strconv.Atoi(strings.TrimSuffix(delayStr, "m"))
		if err != nil {
			return 0, err
		}
		return mins * 60 * 1000, nil
	}

	ms, err := strconv.Atoi(delayStr)
	if err != nil {
		return 0, err
	}
	return ms, nil
}

// Example usage
func ExampleScript() string {
	return `
REM OpenFable Ducky Script Example
REM Target: Windows 10/11
DELAY 3000
GUI r
DELAY 500
STRING cmd
DELAY 500
ENTER
DELAY 1000
STRING whoami
ENTER
DELAY 500
STRING exit
ENTER
`
}
