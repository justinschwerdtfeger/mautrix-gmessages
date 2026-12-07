package connector

import "testing"

func TestDetectHEICHeader(t *testing.T) {
	cases := []struct {
		name string
		hdr  []byte
		want string
	}{
		{"heic", []byte("\x00\x00\x00\x18ftypheic\x00\x00\x00\x00"), "image/heic"},
		{"mif1", []byte("\x00\x00\x00\x18ftypmif1\x00\x00\x00\x00"), "image/heic"},
		{"msf1", []byte("\x00\x00\x00\x38ftypmsf1\x00\x00\x00\x00"), "image/heic-sequence"},
		{"jpeg", []byte("\xff\xd8\xff\xe0\x00\x10JFIF\x00\x01"), ""},
		{"short", []byte("ftyp"), ""},
	}
	for _, tc := range cases {
		if got := detectHEICHeader(tc.hdr); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestReplaceHEICExt(t *testing.T) {
	cases := []struct {
		in, ext, want string
	}{
		{"IMG_1234.HEIC", ".jpg", "IMG_1234.jpg"},
		{"sticker.heic", ".png", "sticker.png"},
		{"live.heics", ".webp", "live.webp"},
		{"photo.heif", ".jpg", "photo.jpg"},
		{"noext", ".png", "noext.png"},
		{"already.png", ".png", "already.png"},
	}
	for _, tc := range cases {
		if got := replaceHEICExt(tc.in, tc.ext); got != tc.want {
			t.Errorf("replaceHEICExt(%q, %q) = %q, want %q", tc.in, tc.ext, got, tc.want)
		}
	}
}
