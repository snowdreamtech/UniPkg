// Copyright (c) 2026 SnowdreamTech. All rights reserved.
// Licensed under the MIT License. See LICENSE file in the project root for full license information.

package pkgmgr

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/snowdreamtech/unipkg/pkg/manifest"
)

var (
	topLevelAllowedFiles = map[string]bool{
		"manifest.toml":       true,
		"checksums.sha256":    true,
		"signature.asc":       true,
		"publisher.asc":       true,
		"notarization.asc":    true,
		"icon.svg":            true,
		"icon.png":            true,
		"LICENSE":             true,
		"README.md":           true,
		"CHANGELOG.md":        true,
		"compose.yaml":        true,
		"compose.yml":         true,
		"docker-compose.yaml": true,
		"docker-compose.yml":  true,
	}
	// ComposeFilenames lists the supported Compose manifest filenames in priority order.
	ComposeFilenames    = []string{"compose.yaml", "compose.yml", "docker-compose.yaml", "docker-compose.yml"}
	topLevelAllowedDirs = map[string]bool{
		"web":    true,
		"bin":    true,
		"assets": true,
		"images": true,
	}
	windowsReservedNames = map[string]bool{
		"CON": true, "PRN": true, "AUX": true, "NUL": true,
		"COM1": true, "COM2": true, "COM3": true, "COM4": true, "COM5": true,
		"COM6": true, "COM7": true, "COM8": true, "COM9": true,
		"LPT1": true, "LPT2": true, "LPT3": true, "LPT4": true, "LPT5": true,
		"LPT6": true, "LPT7": true, "LPT8": true, "LPT9": true,
	}
	pngMagic    = []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}
	svgDangerRe = regexp.MustCompile(`(?i)(<\s*script\b|javascript\s*:|\bon[a-z]+\s*=)`)
)

// ArchiveLimits allows overriding default size/count caps for admin-configured large packages.
type ArchiveLimits struct {
	MaxCompressedBytes   int64
	MaxSingleFileBytes   int64
	MaxUncompressedBytes int64
	MaxFileCount         int
}

func (l ArchiveLimits) withDefaults() ArchiveLimits {
	if l.MaxCompressedBytes <= 0 {
		l.MaxCompressedBytes = MaxPackageUploadBytes
	}
	if l.MaxSingleFileBytes <= 0 {
		l.MaxSingleFileBytes = MaxSingleFileBytes
	}
	if l.MaxUncompressedBytes <= 0 {
		l.MaxUncompressedBytes = MaxUncompressedBytes
	}
	if l.MaxFileCount <= 0 {
		l.MaxFileCount = MaxFileCount
	}
	return l
}

// ExtractedPackage holds the parsed metadata, control files, and SHA-256 digests of all extracted files.
type ExtractedPackage struct {
	Manifest         *manifest.Manifest
	ManifestRaw      []byte
	ChecksumsRaw     []byte
	SignatureRaw     []byte
	PublisherRaw     []byte
	NotarizationRaw  []byte
	ReadmeRaw        []byte
	ChangelogRaw     []byte
	IconExt          string
	IconRaw          []byte
	FileDigests      map[string]string // archive relative path -> hex sha256
	CompressedSize   int64
	UncompressedSize int64
	FileCount        int
}

// CheckGzipMagic verifies the first two bytes of r are 0x1f 0x8b.
func CheckGzipMagic(r io.Reader) error {
	var hdr [2]byte
	if _, err := io.ReadFull(r, hdr[:]); err != nil {
		return errors.New("invalid .uni package: file is empty or unreadable")
	}
	if hdr[0] != 0x1f || hdr[1] != 0x8b {
		return errors.New("invalid .uni package: not a valid gzip archive")
	}
	return nil
}

// ValidateArchivePath enforces path length, depth, traversal, Windows reserved names, and top-level whitelist.
func ValidateArchivePath(entryName string, isDir bool) error {
	if entryName == "" {
		return errors.New("archive entry has empty path")
	}
	if strings.HasPrefix(entryName, "./") || strings.HasPrefix(entryName, "/") || strings.ContainsRune(entryName, '\\') {
		return fmt.Errorf("invalid archive path %q: must be relative without ./ or leading /", entryName)
	}
	clean := strings.TrimSuffix(entryName, "/")
	if clean == "" || len(clean) > 256 {
		return fmt.Errorf("invalid archive path length for %q", entryName)
	}
	segments := strings.Split(clean, "/")
	if len(segments) > 16 {
		return fmt.Errorf("archive path %q exceeds max depth of 16", entryName)
	}

	for i, seg := range segments {
		if seg == "" || seg == "." || seg == ".." {
			return fmt.Errorf("archive path %q contains invalid segment %q", entryName, seg)
		}
		if strings.TrimSpace(seg) != seg {
			return fmt.Errorf("archive path %q has leading or trailing whitespace", entryName)
		}
		for _, r := range seg {
			if r < 0x20 || r == 0x7f {
				return fmt.Errorf("archive path %q contains control characters", entryName)
			}
		}
		base := strings.ToUpper(strings.Split(seg, ".")[0])
		if windowsReservedNames[base] {
			return fmt.Errorf("archive path %q uses reserved device name %q", entryName, seg)
		}
		if i == 0 {
			if len(segments) == 1 && !isDir {
				if !topLevelAllowedFiles[seg] {
					return fmt.Errorf("unexpected top-level file %q in .uni archive", entryName)
				}
			} else if !topLevelAllowedDirs[seg] {
				return fmt.Errorf("unexpected top-level directory %q in .uni archive", seg)
			}
		}
	}
	return nil
}

// ValidateIconBytes checks PNG magic or SVG safety.
func ValidateIconBytes(name string, data []byte) error {
	switch name {
	case "icon.png":
		if len(data) < len(pngMagic) || !bytes.Equal(data[:len(pngMagic)], pngMagic) {
			return errors.New("icon.png failed PNG magic header verification")
		}
	case "icon.svg":
		lower := strings.ToLower(string(data))
		if !strings.Contains(lower, "<svg") {
			return errors.New("icon.svg missing <svg root element")
		}
		if svgDangerRe.Match(data) {
			return errors.New("icon.svg contains forbidden script, event handler, or javascript: URI")
		}
	}
	return nil
}

// ExtractSafe streams a .uni (tar.gz) file into stagingDir while enforcing all security invariants.
func ExtractSafe(uniPath, stagingDir string, limits ArchiveLimits) (*ExtractedPackage, error) {
	limits = limits.withDefaults()

	stat, err := os.Stat(uniPath)
	if err != nil {
		return nil, fmt.Errorf("failed to stat package %s: %w", uniPath, err)
	}
	if stat.Size() > limits.MaxCompressedBytes {
		return nil, fmt.Errorf("package size %d exceeds limit %d", stat.Size(), limits.MaxCompressedBytes)
	}

	f, err := os.Open(uniPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open package %s: %w", uniPath, err)
	}
	defer f.Close()

	if err := CheckGzipMagic(f); err != nil {
		return nil, err
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}

	gzr, err := gzip.NewReader(io.LimitReader(f, limits.MaxCompressedBytes))
	if err != nil {
		return nil, fmt.Errorf("invalid gzip stream: %w", err)
	}
	defer gzr.Close()
	gzr.Multistream(false) // reject concatenated multi-member gzip streams

	return extractTarStream(gzr, stagingDir, stat.Size(), limits)
}

func extractTarStream(r io.Reader, stagingDir string, compressedSize int64, limits ArchiveLimits) (*ExtractedPackage, error) {
	tr := tar.NewReader(io.LimitReader(r, limits.MaxUncompressedBytes+1))
	pkg := &ExtractedPackage{
		FileDigests:    make(map[string]string),
		CompressedSize: compressedSize,
	}

	seenExact := make(map[string]bool)
	seenLower := make(map[string]bool)

	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("corrupt tar stream: %w", err)
		}

		// Ignore standard PAX global extended header safely.
		if hdr.Typeflag == tar.TypeXGlobalHeader {
			continue
		}

		isDir := hdr.Typeflag == tar.TypeDir
		if hdr.Typeflag != tar.TypeReg && !isDir {
			return nil, fmt.Errorf("forbidden tar entry type %v for %q (symlinks, hardlinks, and device nodes are prohibited)", hdr.Typeflag, hdr.Name)
		}

		if err := ValidateArchivePath(hdr.Name, isDir); err != nil {
			return nil, err
		}

		normPath := strings.TrimSuffix(hdr.Name, "/")
		if seenExact[normPath] {
			return nil, fmt.Errorf("duplicate archive entry %q", normPath)
		}
		lowerPath := strings.ToLower(normPath)
		if seenLower[lowerPath] {
			return nil, fmt.Errorf("case-conflicting archive entry %q", normPath)
		}
		seenExact[normPath] = true
		seenLower[lowerPath] = true

		pkg.FileCount++
		if pkg.FileCount > limits.MaxFileCount {
			return nil, fmt.Errorf("archive exceeds max file count %d", limits.MaxFileCount)
		}

		targetPath := filepath.Join(stagingDir, filepath.FromSlash(normPath))
		if isDir {
			if err := os.MkdirAll(targetPath, 0o755); err != nil {
				return nil, fmt.Errorf("failed to create directory %s: %w", targetPath, err)
			}
			continue
		}

		if err := extractRegularFile(tr, hdr, normPath, targetPath, pkg, limits); err != nil {
			return nil, err
		}
	}

	if pkg.Manifest == nil {
		return nil, errors.New("missing required manifest.toml in .uni package")
	}
	if pkg.ChecksumsRaw == nil {
		return nil, errors.New("missing required checksums.sha256 in .uni package")
	}
	if err := validateExtractedStructure(stagingDir, pkg); err != nil {
		return nil, err
	}
	return pkg, nil
}

func extractRegularFile(tr io.Reader, hdr *tar.Header, normPath, targetPath string, pkg *ExtractedPackage, limits ArchiveLimits) error {
	maxSize := limits.MaxSingleFileBytes
	switch normPath {
	case "manifest.toml":
		maxSize = MaxManifestBytes
	case "signature.asc":
		maxSize = MaxSignatureBytes
	case "publisher.asc":
		maxSize = MaxPublisherBytes
	case "notarization.asc":
		maxSize = MaxNotarizationBytes
	case "icon.svg":
		maxSize = MaxIconSVGBytes
	case "icon.png":
		maxSize = MaxIconPNGBytes
	case "LICENSE", "README.md", "CHANGELOG.md":
		maxSize = MaxDocBytes
	case "checksums.sha256":
		maxSize = MaxChecksumsBytes
	}

	if hdr.Size < 0 || hdr.Size > maxSize {
		return fmt.Errorf("file %q size %d exceeds limit %d", normPath, hdr.Size, maxSize)
	}
	pkg.UncompressedSize += hdr.Size
	if pkg.UncompressedSize > limits.MaxUncompressedBytes {
		return fmt.Errorf("total uncompressed size exceeds limit %d", limits.MaxUncompressedBytes)
	}

	if err := os.MkdirAll(filepath.Dir(targetPath), 0o755); err != nil {
		return fmt.Errorf("failed to create parent directory for %s: %w", targetPath, err)
	}

	mode := os.FileMode(0o644)
	if strings.HasPrefix(normPath, "bin/") && (hdr.Mode&0o111 != 0) {
		mode = 0o755
	}

	out, err := os.OpenFile(targetPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return fmt.Errorf("failed to create file %s: %w", targetPath, err)
	}

	hasher := sha256.New()
	var buf bytes.Buffer
	needMemBuf := isBufferedControlOrDoc(normPath)
	mw := io.MultiWriter(out, hasher)
	if needMemBuf {
		mw = io.MultiWriter(out, hasher, &buf)
	}

	written, copyErr := io.Copy(mw, io.LimitReader(tr, maxSize+1))
	closeErr := out.Close()
	if copyErr != nil {
		return fmt.Errorf("failed to extract %q: %w", normPath, copyErr)
	}
	if closeErr != nil {
		return fmt.Errorf("failed to close %q: %w", normPath, closeErr)
	}
	if written > maxSize {
		return fmt.Errorf("file %q exceeded size limit %d during stream read", normPath, maxSize)
	}

	pkg.FileDigests[normPath] = hex.EncodeToString(hasher.Sum(nil))
	if needMemBuf {
		return populateControlFile(normPath, buf.Bytes(), pkg)
	}
	return nil
}

func isBufferedControlOrDoc(normPath string) bool {
	switch normPath {
	case "manifest.toml", "checksums.sha256", "signature.asc", "publisher.asc", "notarization.asc",
		"icon.svg", "icon.png", "README.md", "CHANGELOG.md":
		return true
	default:
		return false
	}
}

func populateControlFile(normPath string, data []byte, pkg *ExtractedPackage) error {
	switch normPath {
	case "manifest.toml":
		m, err := manifest.Parse(data)
		if err != nil {
			return fmt.Errorf("invalid manifest.toml: %w", err)
		}
		if !m.IsUniPackage() {
			return errors.New("manifest.toml in .uni package must declare spec_version")
		}
		pkg.Manifest = m
		pkg.ManifestRaw = data
	case "checksums.sha256":
		pkg.ChecksumsRaw = data
	case "signature.asc":
		pkg.SignatureRaw = data
	case "publisher.asc":
		pkg.PublisherRaw = data
	case "notarization.asc":
		pkg.NotarizationRaw = data
	case "README.md":
		pkg.ReadmeRaw = data
	case "CHANGELOG.md":
		pkg.ChangelogRaw = data
	case "icon.svg", "icon.png":
		if err := ValidateIconBytes(normPath, data); err != nil {
			return err
		}
		if normPath == "icon.svg" || pkg.IconExt == "" {
			pkg.IconExt = strings.TrimPrefix(normPath, "icon.")
			pkg.IconRaw = data
		}
	}
	return nil
}

func validateExtractedStructure(stagingDir string, pkg *ExtractedPackage) error {
	hasBin := false
	hasCompose := false
	hasWebIndex := false

	for relPath := range pkg.FileDigests {
		if strings.HasPrefix(relPath, "bin/") {
			hasBin = true
		}
		if IsComposeFilename(relPath) {
			hasCompose = true
		}
		if relPath == "web/index.html" {
			hasWebIndex = true
		}
	}

	switch pkg.Manifest.Runtime.Type {
	case manifest.RuntimeStatic:
		if !hasWebIndex {
			return errors.New("static runtime requires web/index.html")
		}
		if hasBin || hasCompose {
			return errors.New("static runtime must not contain bin/ or compose file")
		}
	case manifest.RuntimeProcess:
		if !hasBin {
			return errors.New("process runtime requires bin/ directory")
		}
		mainRel := pkg.Manifest.Runtime.Main
		if _, ok := pkg.FileDigests[mainRel]; !ok {
			return fmt.Errorf("process runtime.main %q not found in package", mainRel)
		}
		mainPath := filepath.Join(stagingDir, filepath.FromSlash(mainRel))
		if err := os.Chmod(mainPath, 0o755); err != nil {
			return fmt.Errorf("failed to set executable permission on %s: %w", mainRel, err)
		}
	case manifest.RuntimeContainer:
		if !hasCompose {
			return errors.New("container runtime requires a compose file (compose.yaml, compose.yml, docker-compose.yaml, or docker-compose.yml)")
		}
		if hasBin {
			return errors.New("container runtime must not contain bin/")
		}
	}
	return nil
}

// IsComposeFilename reports whether name is one of the supported Compose manifest filenames.
func IsComposeFilename(name string) bool {
	for _, candidate := range ComposeFilenames {
		if name == candidate {
			return true
		}
	}
	return false
}
