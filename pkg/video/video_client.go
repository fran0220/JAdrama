package video

type VideoClient interface {
	GenerateVideo(imageURL, prompt string, opts ...VideoOption) (*VideoResult, error)
	GetTaskStatus(taskID string) (*VideoResult, error)
}

type VideoResult struct {
	TaskID       string
	Status       string
	VideoURL     string
	ThumbnailURL string
	Duration     int
	Width        int
	Height       int
	Error        string
	Completed    bool
}

type VideoOptions struct {
	Model              string
	Duration           int
	FPS                int
	Resolution         string
	AspectRatio        string
	Style              string
	MotionLevel        int
	CameraMotion       string
	Seed               int64
	FirstFrameURL      string
	LastFrameURL       string
	ReferenceImageURLs []string
}

type VideoOption func(*VideoOptions)

func WithModel(model string) VideoOption {
	return func(o *VideoOptions) {
		o.Model = model
	}
}

func WithDuration(duration int) VideoOption {
	return func(o *VideoOptions) {
		o.Duration = duration
	}
}

func WithFPS(fps int) VideoOption {
	return func(o *VideoOptions) {
		o.FPS = fps
	}
}

func WithResolution(resolution string) VideoOption {
	return func(o *VideoOptions) {
		o.Resolution = resolution
	}
}

func WithAspectRatio(ratio string) VideoOption {
	return func(o *VideoOptions) {
		o.AspectRatio = ratio
	}
}

func WithStyle(style string) VideoOption {
	return func(o *VideoOptions) {
		o.Style = style
	}
}

func WithMotionLevel(level int) VideoOption {
	return func(o *VideoOptions) {
		o.MotionLevel = level
	}
}

func WithCameraMotion(motion string) VideoOption {
	return func(o *VideoOptions) {
		o.CameraMotion = motion
	}
}

func WithSeed(seed int64) VideoOption {
	return func(o *VideoOptions) {
		o.Seed = seed
	}
}

func WithFirstFrame(url string) VideoOption {
	return func(o *VideoOptions) {
		o.FirstFrameURL = url
	}
}

func WithLastFrame(url string) VideoOption {
	return func(o *VideoOptions) {
		o.LastFrameURL = url
	}
}

func WithReferenceImages(urls []string) VideoOption {
	return func(o *VideoOptions) {
		o.ReferenceImageURLs = urls
	}
}
