package ffmpeg

import (
	"context"
	"fmt"
	"os"

	tools "github.com/kane601/go-ytools/utils"
)

// FFmpegAudioOperation ...
type ffMpegPictureImpl struct {
}

func (ff *ffMpegPictureImpl) TranscodeToPicture(ctx context.Context, inp string, width, heigth int64, outp string) (err error) {
	defer func() {
		if err != nil {
			tools.RemoveFile(outp)
		}
	}()
	tools.CreateDirs(tools.PathParent(outp))
	os.Remove(outp)

	sec := float64(caclResultDurationMs(inp)) / 1000
	if sec >= 60 {
		sec = 30.0
	} else {
		sec /= 2
	}

	return callOperation(ctx, nil, localFFExe("ffmpeg"), "-y", "-loglevel", "error", "-i", inp,
		"-ss", fmt.Sprintf("%.2f", sec),
		"-vframes", "1", "-s", fmt.Sprintf("%dx%d", width, heigth), outp)
}
