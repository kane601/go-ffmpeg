package ffmpeg

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	tools "github.com/kane601/go-ytools/utils"
)

var cpuRemain float64

func youtubedlDir() string {
	name := ""
	if runtime.GOOS == "windows" {
		name = "youtube-dl.exe"
	} else {
		name = "youtube-dl"
	}
	path := tools.AutoSelectAndCopyFile(name, true, false)
	return tools.AbsParent(path)
}

func calcThreadCountPara() (para []string) {
	para = make([]string, 0)
	if cpuRemain <= 0 || cpuRemain >= 1 {
		return
	}
	thread := int(float64(runtime.NumCPU()) * (1 - cpuRemain))
	if thread <= 0 {
		thread = 1
	}
	para = []string{"–threads", fmt.Sprintf("%d", thread)}
	return
}

func caclResultDurationMs(inputs ...string) uint64 {

	ff := NewFFmpegMedia()
	totalDur := uint64(0)
	for _, p := range inputs {
		if len(p) > 0 {
			ms, _ := ff.ProbeDuration(p)
			if ms > totalDur {
				totalDur = ms
			}
		}
	}
	return totalDur
}

func caclDurationMsAndAudioItoffset(pv, pa string) (uint64, float64) {
	if pv == "" || pa == "" {
		dur := caclResultDurationMs(pv, pa)
		return dur, 0
	}

	ff := NewFFmpegMedia()

	durV, startV := ff.ProbeDuration(pv)
	durA, startA := ff.ProbeDuration(pa)

	dur := durV
	if durA > durV {
		dur = durA
	}

	aoffset := float64(0)
	if startA != startV {
		aoffset = startA - startV
		if aoffset < 0 {
			aoffset = startV - startA
		}
	}
	return dur, aoffset
}

/*
frame=9040
fps=449.22
stream_0_1_q=-1.0
bitrate= 319.3kbits/s
total_size=15036985
out_time_us=376704000
out_time_ms=376704000
out_time=00:06:16.704000
dup_frames=0
drop_frames=0
speed=18.7x
progress=end
*/

func parseFFmpegProgOutput(ctx context.Context, r io.Reader, totalDur uint64, progFun ProcSink) {
	reTimeMs := regexp.MustCompile(`out_time_ms=(\d+)`)
	reTotalSize := regexp.MustCompile(`total_size=(\d+)`)

	rd := bufio.NewReader(r)
	procSize := int64(0)
	lastMs := int64(0)
	lastTime := time.Now()
	for {
		li, _, err := rd.ReadLine()
		if err != nil {
			return
		}
		line := strings.TrimSpace(string(li))
		totalSizeSub := reTotalSize.FindStringSubmatch(line)
		if len(totalSizeSub) == 2 {
			procSize, _ = strconv.ParseInt(totalSizeSub[1], 0, 63)
			continue
		}

		timeMsSub := reTimeMs.FindStringSubmatch(line)
		if len(timeMsSub) == 2 && progFun != nil {
			curMs, _ := strconv.ParseInt(timeMsSub[1], 0, 63)
			curMs /= 1000

			prog := float64(0)
			if totalDur > 0 {
				prog = float64(curMs) / float64(totalDur)
				if prog > 1.0 {
					prog = 1.0
				}
			}

			eta := int64(0)
			speed := float64(curMs-lastMs) / float64(time.Since(lastTime))
			if speed > 0 {
				eta = int64(time.Duration(float64(int64(totalDur)-curMs) / speed).Seconds())
			}
			lastMs = curMs
			lastTime = time.Now()

			progFun(procSize, prog, eta)

			continue
		}

		if line == "progress=end" {
			if progFun != nil && tools.IsContextDone(ctx) {
				//progFun(procSize, 1.0, 0)
			}
			break
		}
	}

}

func correctOutputFile(pin, pout string) (newout, oldout string, rename bool) {
	defer func() {
		if tools.IsWin() {
			strings.ReplaceAll(newout, "/", "\\")
		} else {
			strings.ReplaceAll(newout, "\\", "/")
		}
	}()

	tools.CreateDirs(tools.PathParent(pout))
	if !tools.IsEqualPath(pin, pout) {
		tools.RemoveFile(pout)
		return pout, pout, false
	}
	newout = tools.JoinPath(tools.PathParent(pout), fmt.Sprintf("%d", tools.RandNum())+filepath.Ext(pout))
	return newout, pout, true
}

func outputStrings(name string, arg ...string) (stdoutLines, stderrLines []string) {
	var stdoutBuff, stderrBuff bytes.Buffer
	c := exec.Command(localFFExe(name), arg...)
	c.Stdout = &stdoutBuff
	c.Stderr = &stderrBuff
	c.Run()
	filterEmpty := func(arr []string) []string {
		res := []string{}
		for _, a := range arr {
			a = strings.TrimSpace(a)
			if a == "" {
				continue
			}
			res = append(res, a)
		}
		return res
	}
	stdoutLines = filterEmpty(strings.Split(strings.ReplaceAll(stdoutBuff.String(), "\r", "\n"), "\n"))
	stderrLines = filterEmpty(strings.Split(strings.ReplaceAll(stderrBuff.String(), "\r", "\n"), "\n"))
	return
}

func localFFExe(name string) string {
	if _ffdir != "" {
		return tools.AddExeSuff(tools.ThePath(_ffdir, name))
	}
	return tools.AddExeSuff(tools.LocalPath(name))
}

var _ffdir string

func SetFFDir(dir string) {
	_ffdir = dir
}
