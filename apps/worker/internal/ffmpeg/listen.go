package ffmpeg

// Listening files (docs/adr/0045).

// Loudness of a listening file: -16 LUFS integrated, the level podcast
// apps and audiobook stores ask for, with true peaks under -1.5 dBTP, so
// every title plays as loud as the next.
const ListenLoudness = "loudnorm=I=-16:TP=-1.5:LRA=11"

// ListenBitrate is the AAC bitrate of a listening file: plenty for speech,
// about 43 MB an hour.
const ListenBitrate = "96k"

// ListenArgs builds the command that turns the first audio track of input
// (a video, a sound file or a narration) into a listening file: stereo AAC
// in an M4A container at output, at an even loudness, with the index at the
// start so playback starts before the whole file arrives. With
// transcription set, it also writes the 16 kHz mono FLAC that Whisper reads,
// from the same decoding, without the loudness filter.
func ListenArgs(input, output, transcription string) []string {
	args := []string{
		"-hide_banner", "-nostdin", "-y", "-loglevel", "error",
		"-i", input,
		"-map", "0:a:0", "-vn",
		"-af", ListenLoudness, "-ar", "44100", "-ac", "2",
		"-c:a", "aac", "-b:a", ListenBitrate,
		"-movflags", "+faststart",
		output,
	}
	if transcription != "" {
		args = append(args, "-map", "0:a:0", "-vn", "-ac", "1", "-ar", "16000", "-c:a", "flac", transcription)
	}
	return args
}
