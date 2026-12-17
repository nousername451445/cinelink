"""Generate synthetic, redistributable media with irregular-to-six-second GOPs."""
import argparse
import pathlib
import subprocess
import tempfile

def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("output", type=pathlib.Path)
    parser.add_argument("--seconds", default=21, type=int)
    parser.add_argument("--size", choices=["320x180","1280x720","1920x1080"], default="320x180")
    opts = parser.parse_args()
    opts.output.parent.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory() as tmp:
        captions = pathlib.Path(tmp, "captions.srt")
        captions.write_text("1\n00:00:01,000 --> 00:00:05,000\nScreening room\n\n"
                            "2\n00:00:09,000 --> 00:00:15,000\nSecond reel\n", encoding="utf-8")
        subprocess.run(["ffmpeg", "-nostdin", "-v", "error", "-y", "-f", "lavfi",
            "-i", f"testsrc2=size={opts.size}:rate=25", "-f", "lavfi", "-i", "sine=frequency=440:sample_rate=48000",
            "-f", "lavfi", "-i", "sine=frequency=660:sample_rate=48000", "-i", str(captions),
            "-map", "0:v", "-map", "1:a", "-map", "2:a", "-map", "3:s", "-t", str(opts.seconds),
            "-c:v", "libx264", "-preset", "veryfast", "-g", "175", "-keyint_min", "175",
            "-sc_threshold", "0", "-c:a", "pcm_s16le", "-c:s", "srt", "-metadata:s:a:0", "language=eng",
            "-metadata:s:a:1", "language=hin", "-metadata:s:s:0", "language=eng", str(opts.output)], check=True)

if __name__ == "__main__":
    main()
