# /// script
# requires-python = ">=3.11,<3.14"
# dependencies = ["faster-whisper==1.2.1", "av==16.1.0"]
# ///
import io
import sys
from itertools import islice
from faster_whisper import WhisperModel

model = WhisperModel("tiny", device="cpu", compute_type="int8", cpu_threads=2)
if __name__ == "__main__":
    segments, _ = model.transcribe(io.BytesIO(sys.stdin.buffer.read()), beam_size=3)
    print(" ".join(s.text.strip() for s in islice(segments, 20)))
