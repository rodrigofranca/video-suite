package storage

// Object keys are always generated from IDs, never from user input
// (file names are only stored as metadata).

// AssetPrefix is the folder that holds everything stored for an asset.
func AssetPrefix(assetID string) string {
	return "assets/" + assetID + "/"
}

// ClipPrefix is the folder that holds a clip's exported files.
func ClipPrefix(assetID, clipID string) string {
	return AssetPrefix(assetID) + "clips/" + clipID + "/"
}

// SourceKey is where an asset's original upload is stored.
func SourceKey(assetID string) string {
	return "assets/" + assetID + "/source/input.mp4"
}

// HLSPrefix is the folder that holds an asset's HLS playlist and segments.
// Everything under assets/*/hls/ is publicly readable (docs/adr/0010).
func HLSPrefix(assetID string) string {
	return "assets/" + assetID + "/hls/"
}

// HLSManifestKey is the key of an asset's HLS playlist.
func HLSManifestKey(assetID string) string {
	return HLSPrefix(assetID) + "index.m3u8"
}

// ThumbnailKey is where an asset's thumbnail image is stored. Thumbnails are
// publicly readable, like the HLS output (docs/adr/0013).
func ThumbnailKey(assetID string) string {
	return "assets/" + assetID + "/thumbnails/thumbnail.jpg"
}

// AudioKey is where an asset's extracted audio (16 kHz mono FLAC) is stored.
// It stays private: only the workers read it.
func AudioKey(assetID string) string {
	return "assets/" + assetID + "/audio/audio.flac"
}

// ClipKey is where an exported clip is stored, one file per format. Clips
// stay private: the API hands out short-lived download links (docs/adr/0020).
func ClipKey(assetID, clipID, format string) string {
	return "assets/" + assetID + "/clips/" + clipID + "/" + format + ".mp4"
}

// SubtitlesKey is where an asset's WebVTT subtitles for a language are
// stored. Subtitles are publicly readable, like the HLS output (docs/adr/0017).
func SubtitlesKey(assetID, language string) string {
	return "assets/" + assetID + "/subtitles/" + language + ".vtt"
}

// VignettePrefix is the private folder of the vignette library
// (docs/adr/0030): openings and closings joined to exported clips.
const VignettePrefix = "library/vignettes/"

// WatermarkPrefix is the private folder of the watermark images (docs/adr/0031).
const WatermarkPrefix = "library/watermarks/"

// WatermarkKey is where an uploaded watermark image is stored, with its
// extension (".png" or ".jpg").
func WatermarkKey(watermarkID, ext string) string {
	return WatermarkPrefix + watermarkID + ext
}

// VignetteKey is where an uploaded vignette is stored.
func VignetteKey(vignetteID string) string {
	return VignettePrefix + vignetteID + ".mp4"
}

// SourceAudioKey is where an uploaded sound file (an audio asset, a podcast
// episode) is stored, with its extension (".mp3", ".m4a" or ".wav").
func SourceAudioKey(assetID, ext string) string {
	return "assets/" + assetID + "/source/input" + ext
}

// SourceTextKey is where a text asset's source text is stored (UTF-8).
func SourceTextKey(assetID string) string {
	return "assets/" + assetID + "/source/input.txt"
}

// NarrationKey is where a text asset's narration (WAV, as the text-to-speech
// provider spoke it) is stored. It stays private: the listening file is made
// from it (docs/adr/0045).
func NarrationKey(assetID string) string {
	return "assets/" + assetID + "/narration/narration.wav"
}

// ListenPrefix is the folder of the file people listen to. Everything under
// assets/*/listen/ is publicly readable, like the HLS output (docs/adr/0045).
func ListenPrefix(assetID string) string {
	return "assets/" + assetID + "/listen/"
}

// ListenKey is an asset's listening file: AAC in an M4A container.
func ListenKey(assetID string) string {
	return ListenPrefix(assetID) + "audio.m4a"
}
