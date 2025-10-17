package ffmpeg

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"sync"
	"time"

	yerror "github.com/kane601/go-ytools/error"
	tools "github.com/kane601/go-ytools/utils"
)

var (
	procLK  sync.Mutex
	procCMD = map[int64][]*exec.Cmd{}
)

func contextWaitOperation(ctx context.Context, opid int64) (err error) {
	ch := make(chan struct{}, 1)

	go func() {
		select {
		case <-ctx.Done():
			terminateOperation(opid)
			err = cancleErr
		case <-ch:
			break
		}
	}()
	e := waitOperation(opid)
	if err == nil {
		err = e
	}
	ch <- struct{}{}
	return err
}

// WaitOperation ...
func waitOperation(opid int64) (err error) {
	ops, err := getOps(opid)
	if err != nil {
		return
	}
	for _, c := range ops {
		err = c.Wait()
	}
	delOps(opid)
	return
}

// TerminateOperation ...
func terminateOperation(opid int64) (err error) {
	ops, err := getOps(opid)
	if err != nil {
		return
	}
	for _, c := range ops {
		tools.SendCtrlC(c.Process)
	}
	return
}

func startOperation(cmd string, arg ...string) (opid int64, err error) {
	c := exec.Command(cmd, arg...)
	c.Stderr = os.Stderr
	err = c.Start()
	if err == nil {
		opid = addOp(0, c)
	}
	return
}

func callOperation(ctx context.Context, fun func(stdout io.Reader) error, cmd string, arg ...string) (err error) {
	if debug {
		fmt.Println(arg)
	}
	c := exec.Command(cmd, arg...)
	stderr, err := c.StderrPipe()
	if err != nil {
		return
	}
	defer stderr.Close()

	var stdout io.ReadCloser
	if fun != nil {
		stdout, err = c.StdoutPipe()
		if err != nil {
			return
		}
		defer stdout.Close()
	}

	err = c.Start()
	if err != nil {
		return
	}
	opid := addOp(0, c)
	wg := sync.WaitGroup{}
	wg.Add(2)

	var outputerr error
	go func() {
		defer wg.Done()
		outputerr = parseStdErrOutput(stderr)
	}()

	var funerr error
	go func() {
		defer wg.Done()
		if fun != nil {
			funerr = fun(stdout)
		}
	}()
	err = contextWaitOperation(ctx, opid)
	wg.Wait()
	if funerr != nil {
		err = funerr
	}
	if outputerr != nil {
		err = outputerr
	}
	return
}

func parseStdErrOutput(r io.Reader) (err error) {
	reErrNoSpace := regexp.MustCompile(`No space left on device`)
	reErrExperi := regexp.MustCompile(`support is experimental, add '(.*)' if you want to use it.`)
	reErrPathInvalid := regexp.MustCompile(`(.*): Invalid argument`)

	rd := bufio.NewReader(r)
	for {
		line, _, e := rd.ReadLine()
		if e != nil {
			break
		}
		fmt.Println(string(line))
		if reErrNoSpace.Match(line) {
			err = spaceErr
			return
		}
		experiSub := reErrExperi.FindStringSubmatch(string(line))
		if len(experiSub) == 2 {
			//实验性功能
			fmt.Println("ffmpeg: support is experimental")
			err = yerror.New(-100, experiSub[1])
			return
		}

		pathSub := reErrPathInvalid.FindStringSubmatch(string(line))
		if len(pathSub) == 2 {
			//路径文件格式不对
			err = yerror.New(-101, pathSub[1])
			return
		}

	}
	return
}

func addOp(opid int64, c *exec.Cmd) int64 {
	procLK.Lock()
	defer procLK.Unlock()
	if opid <= 0 {
		opid = time.Now().UnixNano()
	}

	ops, ok := procCMD[opid]
	if !ok {
		ops = make([]*exec.Cmd, 0, 2)
	}
	ops = append(ops, c)
	procCMD[opid] = ops
	return opid
}

func getOps(opid int64) (ops []*exec.Cmd, err error) {
	procLK.Lock()
	defer procLK.Unlock()
	ops, ok := procCMD[opid]
	if !ok {
		err = fmt.Errorf("not find operation")
		return
	}
	return
}

func delOps(opid int64) {
	procLK.Lock()
	delete(procCMD, opid)
	procLK.Unlock()
}
