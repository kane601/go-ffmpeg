package ffmpeg

import "strings"

func VCodecToExt(codec string) string {
	codec = strings.Trim(strings.ToLower(codec), ".")
	switch {
	case strings.HasPrefix(codec, "h263"), strings.HasPrefix(codec, "h264"),
		strings.HasPrefix(codec, "h265"), strings.HasPrefix(codec, "mp4v"),
		strings.HasPrefix(codec, "mpg4"), strings.HasPrefix(codec, "mpeg4"),
		strings.HasPrefix(codec, "mpeg1video"), strings.HasPrefix(codec, "mp4"),
		strings.HasPrefix(codec, "avc"):
		return "mp4"
	case strings.HasPrefix(codec, "vp9"), strings.HasPrefix(codec, "av1"),
		strings.HasPrefix(codec, "vp8"), strings.HasPrefix(codec, "webm"):
		return "webm"
	case strings.HasPrefix(codec, "matroska"):
		return "mkv"
	case strings.HasPrefix(codec, "ogg"):
		return "ogg"
	case strings.HasPrefix(codec, "ogv"):
		return "ogv"
	case strings.HasPrefix(codec, "mov"):
		return "mov"
	case strings.HasPrefix(codec, "flv"):
		return "flv"
	}
	return "mkv"
}

func ACodecToExt(codec string) string {
	codec = strings.Trim(strings.ToLower(codec), ".")
	switch {
	case strings.HasPrefix(codec, "aac"), strings.HasPrefix(codec, "ac3"),
		strings.HasPrefix(codec, "opus"), strings.HasPrefix(codec, "vorbis"),
		strings.HasPrefix(codec, "avc"):
		return "m4a"
	case strings.HasPrefix(codec, "wav"):
		return "wav"
	case strings.HasPrefix(codec, "mp3"), strings.HasPrefix(codec, "mp2"):
		return "mp3"
	case strings.HasPrefix(codec, "oga"):
		return "ogg"
	}
	return "m4a"
}

func GuessToExt(hintExtJoinSpace, vcode, acode string) (ret string) {

	_aGuessFormat := func() {
		if strings.Contains(hintExtJoinSpace, "m4a") {
			ret = "m4a"
		} else if strings.Contains(hintExtJoinSpace, "mp3") {
			ret = "mp3"
		} else if strings.Contains(hintExtJoinSpace, "wav") {
			ret = "wav"
		} else {
			ret = ACodecToExt(acode)
		}
	}

	_vGuessFormat := func() {
		if strings.Contains(hintExtJoinSpace, "mp4") || strings.Contains(hintExtJoinSpace, "mpeg") {
			ret = "mp4"
		} else if strings.Contains(hintExtJoinSpace, "mkv") {
			ret = "mkv"
		} else if strings.Contains(hintExtJoinSpace, "webm") {
			ret = "webm"
		} else if strings.Contains(hintExtJoinSpace, "flv") {
			ret = "flv"
		} else if strings.Contains(hintExtJoinSpace, "mov") {
			ret = "mov"
		} else if strings.Contains(hintExtJoinSpace, "ogg") {
			ret = "ogg"
		} else {
			ret = VCodecToExt(vcode)
		}
	}

	if vcode == "" && acode != "" {
		_aGuessFormat()
		if ret == "" {
			_vGuessFormat()
		}
	} else {
		_vGuessFormat()
		if ret == "" {
			_aGuessFormat()
		}
	}

	return
}
