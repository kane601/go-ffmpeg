package ffmpeg

import (
	"context"
)

/*
	windows下需要依赖windows-kill.exe
*/

// ViceFile //副音频文件
type ViceFile struct {
	Path       string
	StartLocal int //在主音频中的起始位置，ms
}

// FadeArg //淡入淡出参数
type FadeArg struct {
	StartLocal int //起始位置,ms
	Duration   int //时长,ms
}

// 音频转换参数
type AudioTranscodePara struct {
	Ac           int
	Ar           int
	Abr          string //采样率128k、256k
	VolumPercent float64
}

type ProcSink func(cursize int64, prog float64, eta int64)

// 音频相关操作
func NewFFmpegAudio() FFmpegAudio {
	return &ffMpegAudioImpl{}
}

// 非音频操作
func NewFFmpegMedia() FFmpegMedia {
	return &ffMpegMediaImpl{}
}

// 图片操作
func NewFFmpegPicture() FFmpegPicture {
	return &ffMpegPictureImpl{}
}

// FFmpegMedia
type FFmpegMedia interface {
	//转换字幕格式
	TranscodeSubtileToAny(ctx context.Context, p, outp string) (err error)
	//获取格式信息
	ProbeFormatAll(p string) (formatinfo map[string]interface{}, err error)
	//时长
	ProbeDuration(p string) (dur uint64, start float64)
	//转换视频格式,合并音视频，嵌入字幕,转换分辨率
	//burn:是否将字幕烧录进视频，否则采用嵌入(部分格式不支持如MP4)
	TranscodeAnyToAny(ctx context.Context, pv, pa, psub string, burn bool, width, height int, outp string, progFun ProcSink, autoItsoffset bool) (err error)
	//转换video到gif
	TranscodeVideoToGif(ctx context.Context, pv string, w, h, fps int, outp string) (err error)

	ProbeAVCodec(p string) (v, a string)
	ProbeExt(p string) string
}

// FFmpegAudio ...
type FFmpegAudio interface {
	//转音频、视频为wav
	TranscodeAnyToWav(ctx context.Context, inp, outp string) (err error)
	//提取音频转为任何格式,ac声道，ar采用率，abr比特率(128k)
	TranscodeAnyToAny(ctx context.Context, inp string, para *AudioTranscodePara, outp string, progFun ProcSink, _ bool) (err error)
	//录音
	RecordAiff(ctx context.Context, outp string, startFun func()) (recordDur int, err error)
	//播放url连接,需要MPV和youtube-dl
	PlayURL(ctx context.Context, url string, startFun func()) (err error)
	//剪切,ms
	Cut(ctx context.Context, inp string, start, len int64, outp string) (err error)
	//混音
	AudioMix(ctx context.Context, mainPath, pre, suf string, files []ViceFile, volumePercent float64, fadein, fadeout *FadeArg, outp string) (err error)
	//混音试听
	PreviewAMix(ctx context.Context, mainPath, pre, suf string, files []ViceFile, volumePercent float64, fadein, fadeout *FadeArg, start, duration int64) (err error)
	//播放切片
	PlaySlice(ctx context.Context, p string, start, duration int64) (err error)
	//播放 ...
	Play(ctx context.Context, p string) (err error)
	//获取格式信息
	ProbeFormatAll(p string) (formatinfo map[string]interface{}, err error)
	//获取时长
	ProbeDuration(p string) (dur uint64, start float64)
}

type FFmpegPicture interface {
	//视频第一针为图片
	TranscodeToPicture(ctx context.Context, inp string, width, heigth int64, outp string) (err error)
}

func SimpleTranscode(ctx context.Context, inp string, outp string) (err error) {
	arg := append([]string{}, "-y", "-i", inp, outp)
	err = callOperation(ctx, nil, localFFExe("ffmpeg"), arg...)
	return
}

func SetGlobalCpuRemain(remain float64) {
	cpuRemain = remain
}

var debug = false

func SetDebug(d bool) {
	debug = d
}
