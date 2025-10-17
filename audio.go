package ffmpeg

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	//"gitlab.easeus.com/yinyajiang/go-portaudio/simpleutil"

	tools "github.com/kane601/go-ytools/utils"
)

type ffMpegAudioImpl struct {
}

// TranscodeAnyToWav 转音频、视频为wav
func (ff *ffMpegAudioImpl) TranscodeAnyToWav(ctx context.Context, inp, outp string) (err error) {
	//ffmpeg -i p -vn -c:a pcm_s32le  output.wav
	outp, oldoutp, rename := correctOutputFile(inp, outp)
	opid, err := startOperation(localFFExe("ffmpeg"), "-loglevel", "error", "-i", inp, "-vn", "-c:a", "pcm_s32le", "-ac", "2", outp)
	if err != nil {
		return
	}
	defer func() {
		if err != nil || tools.IsContextDone(ctx) {
			tools.RemoveFile(outp)
		} else if rename {
			os.Rename(outp, oldoutp)
		}
	}()
	return contextWaitOperation(ctx, opid)
}

func (ff *ffMpegAudioImpl) transcodeAnyToAny(ctx context.Context, inp string, para *AudioTranscodePara, outp string, progFun ProcSink) (err error) {
	outp, oldoutp, rename := correctOutputFile(inp, outp)
	defer func() {
		if err != nil || tools.IsContextDone(ctx) {
			tools.RemoveFile(outp)
		} else if rename {
			os.Rename(outp, oldoutp)
		}
	}()

	realName := outp
	if filepath.Ext(outp) == ".m4r" {
		os.Remove(outp)
		outp += ".m4a"
	}

	arg := []string{"-i", inp, "-vn"}
	if para != nil && para.Ac > 0 {
		arg = append(arg, "-ac", fmt.Sprintf("%d", para.Ac))
	}
	if para != nil && para.Ar > 0 {
		arg = append(arg, "-ar", fmt.Sprintf("%d", para.Ar))
	}
	if para != nil && len(para.Abr) > 0 {
		arg = append(arg, "-b:a", para.Abr)
	}
	if para != nil && para.VolumPercent != 1 && para.VolumPercent != 0 {
		arg = append(arg, "-af", fmt.Sprintf("volume=%.1f", para.VolumPercent))
	}
	os.Remove(outp)
	arg = append(arg, "-y", "-loglevel", "error", "-progress", "pipe:1", "-nostats", outp)
	fmt.Println(arg)

	totalMs := caclResultDurationMs(inp)
	err = callOperation(ctx, func(stdout io.Reader) error {
		parseFFmpegProgOutput(ctx, stdout, totalMs, progFun)
		return nil
	}, localFFExe("ffmpeg"), arg...)

	if err != nil {
		return
	}
	return os.Rename(outp, realName)
}

// TranscodeAnyToAny 提取音频转为任何格式
func (ff *ffMpegAudioImpl) TranscodeAnyToAny(ctx context.Context, inp string, para *AudioTranscodePara, outp string, progFun ProcSink, _ bool) (err error) {
	return ff.transcodeAnyToAny(ctx, inp, para, outp, progFun)
}

// RecordAiff  录音
func (ff *ffMpegAudioImpl) RecordAiff(ctx context.Context, outp string, startFun func()) (recordDur int, err error) {
	// var f *os.File

	// f, err = tools.CreateFile(outp)
	// if err != nil {
	// 	//goto portaudio
	// 	return
	// }
	// defer f.Close()
	// name, rddur, err := simpleutil.RecordAiff(ctx, f, startFun)
	// if err != nil && len(name) == 0 {
	// 	err = yerror.New(1088, err)
	// }
	// recordDur = int(rddur)
	return
}

// PlayURL 播放url连接,需要MPV和youtube-dl
func (ff *ffMpegAudioImpl) PlayURL(ctx context.Context, url string, startFun func()) (err error) {
	dir := youtubedlDir()
	tools.AppendPathEnv(dir)

	c := exec.Command(localFFExe("mpv"), "--no-video", "--msg-level=all=info", url)
	stdout, err := c.StdoutPipe()
	if err != nil {
		return
	}
	err = c.Start()
	if err != nil {
		return
	}

	exitCh := make(chan struct{}, 1)
	go func() {
		r := bufio.NewReader(stdout)
	loop:
		for {
			select {
			case <-exitCh:
				break loop
			default:
			}
			line, _, e := r.ReadLine()
			if e != nil {
				break
			}
			if len(line) > 0 {
				fmt.Println(string(line))
				if -1 != strings.Index(string(line), "AO:") ||
					-1 != strings.Index(string(line), "VO:") {
					if nil != startFun {
						startFun()
					}
				}
			}
		}
	}()

	opid := addOp(0, c)
	err = contextWaitOperation(ctx, opid)
	exitCh <- struct{}{}
	return
}

// Cut 剪切,ms
func (ff *ffMpegAudioImpl) Cut(ctx context.Context, inp string, start, len int64, outp string) (err error) {
	//ffmpeg -i p  -ss start -t len -c copy outp
	os.Remove(outp)
	opid, err := startOperation(localFFExe("ffmpeg"), "-loglevel", "error", "-i", inp, "-ss", fmt.Sprintf("%.1f", float64(start)/1000), "-t", fmt.Sprintf("%.1f", float64(len)/1000),
		"-c", "copy", "-loglevel", "error", outp)
	if err != nil {
		return
	}
	return contextWaitOperation(ctx, opid)
}

// AudioMix ...
func (ff *ffMpegAudioImpl) AudioMix(ctx context.Context, mainPath, pre, suf string, files []ViceFile, volumePercent float64, fadein, fadeout *FadeArg, outp string) (err error) {
	if len(files) == 0 && volumePercent == 1.0 && fadein == nil && fadeout == nil {
		//copyfile
		return tools.CopyFile(ctx, mainPath, outp)
	}
	args := ff.makeAMixArgs(mainPath, pre, suf, files, volumePercent, fadein, fadeout, 0, 0)

	m4r := false
	if strings.HasSuffix(outp, ".m4r") {
		m4r = true
		outp = tools.SetPathExt(outp, ".m4a")
	}
	args = append(args, outp)

	os.Remove(outp)
	opid, err := startOperation(localFFExe("ffmpeg"), args...)
	if err != nil {
		return
	}
	err = contextWaitOperation(ctx, opid)
	if err != nil {
		return
	}

	if m4r {
		tools.SetFileExt(outp, ".m4r")
	}
	return
}

// PlaySlice ...
func (ff *ffMpegAudioImpl) PlaySlice(ctx context.Context, p string, start, duration int64) (err error) {
	opid, err := startOperation(localFFExe("ffplay"), "-i", p, "-ss", fmt.Sprintf("%.1f", float64(start)/1000), "-t", fmt.Sprintf("%.1f", float64(duration)/1000), "-autoexit", "-nodisp", "-loglevel", "error")
	if err != nil {
		return
	}
	return contextWaitOperation(ctx, opid)
}

// PlayFull ...
func (ff *ffMpegAudioImpl) Play(ctx context.Context, p string) (err error) {
	opid, err := startOperation(localFFExe("ffplay"), "-i", p, "-autoexit", "-nodisp", "-loglevel", "error")
	if err != nil {
		return
	}
	return contextWaitOperation(ctx, opid)
}

func (ff *ffMpegAudioImpl) ProbeFormatAll(p string) (formatinfo map[string]interface{}, err error) {
	return NewFFmpegMedia().ProbeFormatAll(p)
}

// 时长
func (ff *ffMpegAudioImpl) ProbeDuration(p string) (dur uint64, start float64) {
	return NewFFmpegMedia().ProbeDuration(p)
}

// 混音
func (ff *ffMpegAudioImpl) PreviewAMix(ctx context.Context, mainPath, pre, suf string, files []ViceFile, volumePercent float64, fadein, fadeout *FadeArg, start, duration int64) (err error) {
	if len(files) == 0 && volumePercent == 1.0 && fadein == nil && fadeout == nil {
		return ff.Play(ctx, mainPath)
	}

	args := ff.makeAMixArgs(mainPath, pre, suf, files, volumePercent, fadein, fadeout, start, duration)
	args = append(args, "-f", "wav", "-") //输出到标准输出
	gen := exec.Command(localFFExe("ffmpeg"), args...)

	play := exec.Command(localFFExe("ffplay"), "-i", "-", "-autoexit", "-nodisp", "-loglevel", "error") //从标准输入读取
	genPipe, err := gen.StdoutPipe()                                                                    //从ffmpeg 的标准输出获取流
	if err != nil {
		return
	}
	play.Stdin = genPipe

	var genErr error
	go func() {
		genErr = gen.Start()
	}()
	err = play.Start()
	if err == nil && genErr == nil {
		opid := addOp(0, gen)
		opid = addOp(opid, play)
		return contextWaitOperation(ctx, opid)
	} else if err == nil {
		err = genErr
	}
	return
}

// 使用ffmpeg录音
func (ff *ffMpegAudioImpl) ffrecordAudio(ctx context.Context, outp string) (err error) {
	// os.Remove(outp)
	// defname, err := simpleutil.GetDefaultInputDeviceName()
	// if err != nil {
	// 	return
	// }

	// capArg := []string{}
	// if runtime.GOOS == "darwin" {
	// 	//-f avfoundation  -i ":defname"
	// 	capArg = append(capArg, "-f", "avfoundation", "-i", `:`+defname)
	// } else {
	// 	// -f dshow -i audio="defname"
	// 	capArg = append(capArg, "-f", "dshow", "-i", "audio="+defname)
	// }
	// capArg = append(capArg, "-c:a", "pcm_s32le", "-ac", "2", "-loglevel", "error", outp)
	// fmt.Println(strings.Join(capArg, " "))
	// opid, err := startOperation("./ffmpeg", capArg...)
	// if err != nil {
	// 	return
	// }
	// return contextWaitOperation(ctx, opid)
	return
}

// 构建混音命令行参数
func (ff *ffMpegAudioImpl) makeAMixArgs(mainPath, pre, suf string, files []ViceFile, volumePercent float64, fadein, fadeout *FadeArg, start, duration int64) (args []string) {
	//-i main -i file1 -i file2...-i prefile -i suffile
	//-filter_complex "[1]adelay=start1|start1[del1],[2]adelay=start2|start2[del2]...,
	//[0][del1][del2]...amix=inputs=3:duration=first[out],
	//[out]afade=t=in:st=fadeinStart:d=fadeinDur[out],
	//[out]afade=t=out:st=fadeoutStart:d=fadeoutDur[out],
	//[out]volume=volumePercent[out],
	//[3][out][4]concat=n=3[out]
	//out.wsv"

	//文件列表
	args = make([]string, 0, 2)
	args = append(args, "-i", mainPath)
	for _, elem := range files {
		args = append(args, "-i", elem.Path)
	}
	if len(pre) > 0 {
		args = append(args, "-i", pre)
	}
	if len(suf) > 0 {
		args = append(args, "-i", suf)
	}

	//过滤参数
	args = append(args, "-filter_complex")
	fileterArg := ""
	isOut := false
	if len(files) > 0 {
		for i, elem := range files {
			if len(fileterArg) > 0 {
				fileterArg += ","
			}
			fileterArg += fmt.Sprintf("[%d]adelay=%d|%d[del%d]", i+1, elem.StartLocal, elem.StartLocal, i+1)
		}
		fileterArg += ",[0]"
		for i := range files {
			fileterArg += fmt.Sprintf("[del%d]", i+1)
		}
		fileterArg += fmt.Sprintf("amix=inputs=%d:duration=first[out]", len(files)+1)
		isOut = true
	}

	if fadein != nil {
		if isOut {
			fileterArg += ",[out]"
		} else {
			fileterArg = "[0]"
		}
		fileterArg += fmt.Sprintf("afade=t=in:st=%.1f:d=%.1f[out]", float64(fadein.StartLocal)/1000, float64(fadein.Duration)/1000)
		isOut = true
	}
	if fadeout != nil {
		if isOut {
			fileterArg += ",[out]"
		} else {
			fileterArg = "[0]"
		}
		fileterArg += fmt.Sprintf("afade=t=out:st=%.1f:d=%.1f[out]", float64(fadeout.StartLocal)/1000, float64(fadeout.Duration)/1000)
		isOut = true
	}
	if volumePercent != 1.0 && volumePercent > 0.0 {
		if isOut {
			fileterArg += ",[out]"
		} else {
			fileterArg += "[0]"
		}
		fileterArg += fmt.Sprintf("volume=%.1f[out]", volumePercent)
		isOut = true
	}

	if len(pre) > 0 || len(suf) > 0 {
		if isOut {
			fileterArg += ","
		}

		n := 1
		//前段
		if len(pre) > 0 {
			fileterArg += fmt.Sprintf("[%d]", len(files)+1)
			n++
		}

		//中间
		if isOut {
			fileterArg += "[out]"
		} else {
			fileterArg += "[0]"
		}

		//后段
		if len(suf) > 0 {
			fileterArg += fmt.Sprintf("[%d]", len(files)+n)
			n++
		}

		fileterArg += fmt.Sprintf("concat=n=%d:v=0:a=1[out]", n)
		isOut = true
	}

	if start >= 0 && duration > 0 {
		if isOut {
			fileterArg += ",[out]"
		} else {
			fileterArg += "[0]"
		}
		fileterArg += fmt.Sprintf("atrim=%.1f:%.1f[out]", float64(start)/1000, float64(start+duration)/1000)
		isOut = true
	}

	if isOut {
		fileterArg = fileterArg[0 : len(fileterArg)-len("[out]")]
	}
	if len(fileterArg) > 0 {
		args = append(args, fileterArg)
	} else {
		args = args[0 : len(args)-1]
	}
	args = append(args, "-ac", "2", "-ar", "44100", "-loglevel", "error")

	if debug {
		fmt.Println(fileterArg)
	}
	return
}
