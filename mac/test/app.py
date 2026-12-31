"""What app.sh needs beside the app: `book <file>` writes a book of many chapters
with a cover, and `voice` is a service that reads with a tone, answers a
question, and says when it was asked to."""
import http.server, io, math, struct, sys, wave, zipfile, zlib


def picture(w=600, h=900):
    rows = b"".join(b"\0" + b"".join(bytes((20 + 200 * y // h, 60 + 90 * x // w, 120 - 80 * y // h)) for x in range(w)) for y in range(h))
    part = lambda kind, data: struct.pack(">I", len(data)) + kind + data + struct.pack(">I", zlib.crc32(kind + data))
    return b"\x89PNG\r\n\x1a\n" + part(b"IHDR", struct.pack(">IIBBBBB", w, h, 8, 2, 0, 0, 0)) + part(b"IDAT", zlib.compress(rows)) + part(b"IEND", b"")


def book(path, chapters=30):
    line = "The ferry left at seven, and nobody on the quay waved. She counted the lamps until the harbor was only a line, then went below to write it down. "
    with zipfile.ZipFile(path, "w") as z:
        z.writestr("META-INF/container.xml", '<container><rootfiles><rootfile full-path="c.opf"/></rootfiles></container>')
        items = "".join(f'<item id="c{n}" href="c{n}.xhtml" media-type="application/xhtml+xml"/>' for n in range(chapters))
        spine = "".join(f'<itemref idref="c{n}"/>' for n in range(chapters))
        z.writestr("c.opf", f'<package><metadata><title>The Last Ferry</title><creator>A. Reader</creator><meta name="cover" content="cover"/></metadata><manifest><item id="cover" href="cover.png" media-type="image/png" properties="cover-image"/>{items}</manifest><spine>{spine}</spine></package>')
        z.writestr("cover.png", picture())
        for n in range(chapters):
            z.writestr(f"c{n}.xhtml", f"<html><body><h1>Chapter {n + 1}</h1>" + f"<p>{line * 3}</p>" * 40 + "</body></html>")


class Voice(http.server.BaseHTTPRequestHandler):
    def answer(self, status, kind, body):
        self.send_response(status)
        self.send_header("Content-Type", kind)
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def do_GET(self):
        self.answer(200, "application/json", b'{"data":[{"id":"speech"}]}')

    def do_POST(self):
        self.rfile.read(int(self.headers.get("Content-Length", 0)))
        print("read", self.path, flush=True)
        if self.path.endswith("/chat/completions"):
            words = "".join('data: {"choices":[{"delta":{"content":"%s "}}]}\n\n' % w for w in "She counted them from the ferry .".split())
            return self.answer(200, "text/event-stream", (words + "data: [DONE]\n\n").encode())
        out = io.BytesIO()
        with wave.open(out, "wb") as w:
            w.setnchannels(1), w.setsampwidth(2), w.setframerate(24000)
            w.writeframes(b"".join(struct.pack("<h", int(6000 * math.sin(n / 12))) for n in range(24000 * 4)))
        self.answer(200, "audio/wav", out.getvalue())

    def log_message(self, *_):
        pass


if sys.argv[1] == "book":
    book(sys.argv[2])
else:
    http.server.ThreadingHTTPServer(("127.0.0.1", 18700), Voice).serve_forever()
