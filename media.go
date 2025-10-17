package ffmpeg

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	yerror "github.com/kane601/go-ytools/error"
	tools "github.com/kane601/go-ytools/utils"
)

// FFmpegAudioOperation ...
type ffMpegMediaImpl struct {
}

func (ff *ffMpegMediaImpl) TranscodeSubtileToAny(ctx context.Context, p, outp string) (err error) {
	if strings.EqualFold(filepath.Ext(p), filepath.Ext(outp)) {
		os.Rename(p, outp)
		return
	}

	defer func() {
		if err != nil || tools.IsContextDone(ctx) {
			tools.RemoveFile(outp)
		}
	}()
	tools.CreateDirs(tools.PathParent(outp))
	os.Remove(outp)

	opid, err := startOperation(localFFExe("ffmpeg"), "-loglevel", "error", "-i", p, outp)
	if err != nil {
		return
	}
	return contextWaitOperation(ctx, opid)
}

// 转换视频格式,合并音视频，嵌入字幕,转换清晰度TranscodeAnyToAny
func (ff *ffMpegMediaImpl) TranscodeAnyToAny(ctx context.Context, pv, pa, psub string, burn bool, width, height int, outp string, progFun ProcSink, autoItsoffset bool) (err error) {
	tmpinp := pv
	if len(tmpinp) == 0 {
		tmpinp = pa
	}
	outp, oldoutp, rename := correctOutputFile(tmpinp, outp)
	defer func() {
		if err != nil || tools.IsContextDone(ctx) {
			tools.RemoveFile(outp)
		} else if rename {
			os.Rename(outp, oldoutp)
		}
	}()

	//总时间
	totalMs, audioItoffset := caclDurationMsAndAudioItoffset(pv, pa)
	if debug {
		fmt.Println("result total:", totalMs)
	}

	//生成临时字幕文件
	if len(psub) > 0 && -1 == strings.Index(".srt .ssa .ass", filepath.Ext(psub)) {
		newpsub := tools.ThePath(fmt.Sprintf("%d.srt", tools.RandNum()))
		fmt.Println("make temp .srt subtitle:", newpsub)
		e := ff.TranscodeSubtileToAny(ctx, psub, newpsub)
		if e != nil {
			psub = ""
			fmt.Println(psub, "is make fail")
		} else {
			psub = newpsub
			defer tools.RemoveFile(psub)
		}
	}

	arg := []string{}
	inum := 0
	if len(pa) > 0 {
		if audioItoffset > 0 && autoItsoffset && len(pv) > 0 {
			arg = append(arg, "-itsoffset", fmt.Sprintf("%.1f", audioItoffset))
		}
		arg = append(arg, "-i", pa)
		inum++
	}
	if len(pv) > 0 {
		arg = append(arg, "-i", pv)
		inum++
	}
	if !burn && len(psub) > 0 {
		arg = append(arg, "-i", psub)
		inum++
	}

	//选音视频
	if len(pa) > 0 {
		arg = append(arg, "-map", "0:a:0?")
		if len(pv) > 0 {
			arg = append(arg, "-map", "1:v:0?")
		}
	} else if len(pv) > 0 {
		arg = append(arg, "-map", "0:a?", "-map", "0:v?")
	}

	//嵌入字幕
	if !burn && len(psub) > 0 {
		arg = append(arg, "-map", fmt.Sprintf("%d:s?", inum-1))
	}

	//改变分辨率和烧录字幕
	if width > 0 || height > 0 || (len(psub) > 0 && burn) {
		arg = append(arg, "-vf")
		vfarg := ""
		//改变分辨率
		if width > 0 || height > 0 {
			vfarg = fmt.Sprintf("scale=%d:%d", width, height)
		}
		//烧录字幕
		if len(psub) > 0 && burn {
			if len(vfarg) > 0 {
				vfarg += ","
			}
			psub = strings.ReplaceAll(psub, "\\", "/")
			psub = strings.ReplaceAll(psub, ":", `\:`)
			vfarg += fmt.Sprintf(`subtitles='%s'`, psub)
		}
		arg = append(arg, vfarg)
	}
	arg = append(arg, "-loglevel", "error", "-progress", "pipe:1", "-nostats", "-y")

	// 添加 faststart 标志
	movflagsIndex := -1
	if pa != "" && pv != "" && strings.HasSuffix(strings.ToLower(outp), "mp4") {
		movflagsIndex = len(arg)
		arg = append(arg, "-movflags", "+faststart")
	}

	ccopyIndex := len(arg)
	arg = append(arg, "-c", "copy")

	arg = append(arg, outp)

	_call := func() {
		err = callOperation(ctx, func(stdout io.Reader) error {
			parseFFmpegProgOutput(ctx, stdout, totalMs, progFun)
			return nil
		}, localFFExe("ffmpeg"), arg...)
	}

	_call()

	if err != nil && movflagsIndex >= 0 && movflagsIndex+2 < len(arg) {
		// 去除-movflags +faststart参数再试一次
		arg = append(arg[:movflagsIndex], arg[movflagsIndex+2:]...)
		_call()
	}

	code, str, valid := yerror.ErrorSplit(err)
	if valid && code == -100 && ccopyIndex >= 0 { //实验性功能
		//添加实验参数
		arg = append(arg[:len(arg)-1], strings.Split(str, " ")...)
		arg = append(arg, outp)
		_call()
	}
	if err != nil && ccopyIndex >= 0 {
		//去除-c copy参数再试一次
		arg = append(arg[:ccopyIndex], outp)
		_call()
	}
	return
}

// 转换视频格式,合并音视频，嵌入字幕,转换清晰度TranscodeAnyToAny
func (ff *ffMpegMediaImpl) TranscodeVideoToGif(ctx context.Context, pv string, w, h, fps int, outp string) (err error) {

	arg := append([]string{}, "-y", "-i", pv)
	if fps != 0 {
		arg = append(arg, "-r", fmt.Sprintf("%d", fps))
	}
	if w != 0 && h != 0 {
		arg = append(arg, "-s", fmt.Sprintf("%dx%d", w, h))
	}
	arg = append(arg, outp)
	err = callOperation(ctx, nil, localFFExe("ffmpeg"), arg...)
	return
}

func (ff *ffMpegMediaImpl) ProbeFormatAll(p string) (formatinfo map[string]interface{}, err error) {

	_probe := func() error {
		return callOperation(context.TODO(), func(stdout io.Reader) (err error) {
			var tmpformat map[string]interface{}
			err = json.NewDecoder(stdout).Decode(&tmpformat)
			if err != nil {
				return
			}
			formatinter, ok := tmpformat["format"]
			if !ok {
				err = fmt.Errorf("probe format fail")
				return
			}
			formatinfo, ok = formatinter.(map[string]interface{})
			if !ok {
				err = fmt.Errorf("probe format parse fail")
				return
			}
			return nil
		}, localFFExe("ffprobe"), "-i", p, "-show_format", "-print_format", "json", "-loglevel", "error")
	}
	err = _probe()
	return
}

// 时长
func (ff *ffMpegMediaImpl) ProbeDuration(p string) (dur uint64, start float64) {
	if !tools.IsExist(localFFExe("ffprobe")) {
		reDur := regexp.MustCompile(`(\d+):(\d+):(\d+)`)
		reStart := regexp.MustCompile(`start:\s*(-?\d+.\d+)`)
		_, stderr := outputStrings("ffmpeg", "-i", p)
		for _, str := range stderr {
			if !strings.HasPrefix(str, "Duration:") {
				continue
			}
			matches := reDur.FindStringSubmatch(str)
			if len(matches) != 4 {
				continue
			}
			hours, _ := strconv.Atoi(matches[1])
			minutes, _ := strconv.Atoi(matches[2])
			seconds, _ := strconv.Atoi(matches[3])
			totalSeconds := hours*3600 + minutes*60 + seconds
			dur = uint64(totalSeconds * 1000)

			matches = reStart.FindStringSubmatch(str)
			if len(matches) == 2 {
				float, err := strconv.ParseFloat(matches[1], 64)
				if err == nil {
					start = float
				}
			}

			break
		}
		return
	}

	formatinfo, err := ff.ProbeFormatAll(p)
	if err != nil {
		fmt.Println(err)
		return
	}

	durinter, ok := formatinfo["duration"]
	if !ok {
		return
	}

	durstr, ok := durinter.(string)
	if ok {
		durflot, err := strconv.ParseFloat(durstr, 64)
		if err != nil {
			return
		}
		durflot *= 1000
		dur = uint64(durflot)
	} else {
		dur, _ = durinter.(uint64)
	}

	startstr, ok := formatinfo["start_time"]
	if ok {
		startflot, e := strconv.ParseFloat(startstr.(string), 64)
		if e != nil {
			start = startflot
		}
	}
	return
}

func (ff *ffMpegMediaImpl) ProbeAVCodec(p string) (video, audio string) {
	vre := regexp.MustCompile(`Video: ([\w_\d]+)`)
	are := regexp.MustCompile(`Audio: ([\w_\d]+)`)
	_, stderr := outputStrings("ffmpeg", "-i", p)
	for _, str := range stderr {
		if video != "" && strings.Contains(str, "comment         : Cover") {
			video = ""
		}
		if !strings.HasPrefix(str, "Stream #0:") {
			continue
		}
		if strings.Contains(str, "Video:") {
			matches := vre.FindStringSubmatch(str)
			if len(matches) < 2 {
				continue
			}
			video = matches[1]
		} else if strings.Contains(str, "Audio:") {
			matches := are.FindStringSubmatch(str)
			if len(matches) < 2 {
				continue
			}
			audio = matches[1]
		}
	}
	return
}

func (ff *ffMpegMediaImpl) ProbeExt(p string) (ret string) {
	var videoc, audioc string
	defer func() {
		if strings.EqualFold(ret, "matroska") {
			ret = "mkv"
		}
		if ret != "" {
			return
		}
		if videoc != "" {
			ret = VCodecToExt(videoc)
		}
		if ret == "" && audioc != "" {
			ret = ACodecToExt(audioc)
		}
	}()

	videoc, audioc = ff.ProbeAVCodec(p)
	_, stderr := outputStrings("ffmpeg", "-i", p)
	for _, str := range stderr {
		if strings.HasPrefix(str, "Input #0") {
			arrs := strings.Split(str, ",")
			if len(arrs) < 3 {
				continue
			}
			arrs = arrs[1 : len(arrs)-1]
			ret = GuessToExt(strings.Join(arrs, " "), videoc, audioc)
			break
		}
	}

	return

}
