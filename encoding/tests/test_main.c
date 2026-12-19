#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#include "base64.h"

/*
 * Tiny test harness: unlike assert(), a failed check is reported and
 * counted, and the remaining tests still run.
 */
static int failures = 0;
static int checks = 0;

static void check_str(const char *label, const char *input, const char *got,
					  const char *want) {
	checks++;
	if (got == NULL && want == NULL)
		return;
	if (got == NULL || want == NULL || strcmp(got, want) != 0) {
		failures++;
		printf("FAIL %s(\"%s\"): got %s%s%s, want %s%s%s\n", label, input,
			   got ? "\"" : "", got ? got : "NULL", got ? "\"" : "",
			   want ? "\"" : "", want ? want : "NULL", want ? "\"" : "");
	}
}

struct vector {
	const char *plain;
	const char *encoded;
};

/* RFC 4648 section 10 test vectors, plus a few extras. */
static const struct vector vectors[] = {
	{"", ""},
	{"f", "Zg=="},
	{"fo", "Zm8="},
	{"foo", "Zm9v"},
	{"foob", "Zm9vYg=="},
	{"fooba", "Zm9vYmE="},
	{"foobar", "Zm9vYmFy"},
	{"my str hello", "bXkgc3RyIGhlbGxv"},
	{"Man", "TWFu"},
	{"hello, world!", "aGVsbG8sIHdvcmxkIQ=="},
	/* High-bit bytes: catches signed-char bugs and exercises '+' and '/'. */
	{"\xff\xff\xff", "////"},
	{"\xfb\xff", "+/8="},
	{"\x80", "gA=="},
};

static const size_t n_vectors = sizeof(vectors) / sizeof(vectors[0]);

static void test_encode(void) {
	for (size_t i = 0; i < n_vectors; i++) {
		char *got = encode64((char *)vectors[i].plain);
		check_str("encode64", vectors[i].plain, got, vectors[i].encoded);
		free(got);
	}
}

static void test_decode(void) {
	for (size_t i = 0; i < n_vectors; i++) {
		char *got = decode64(vectors[i].encoded);
		check_str("decode64", vectors[i].encoded, got, vectors[i].plain);
		free(got);
	}
}

static void test_round_trip(void) {
	/* Every length 0..64 hits all three padding cases many times. */
	char buf[65];
	for (size_t len = 0; len <= 64; len++) {
		for (size_t i = 0; i < len; i++)
			buf[i] = (char)('A' + (i * 7 + len) % 58);
		buf[len] = '\0';

		char *enc = encode64(buf);
		char *dec = enc ? decode64(enc) : NULL;
		check_str("round_trip", buf, dec, buf);
		free(enc);
		free(dec);
	}
}

static void test_decode_invalid(void) {
	const char *bad[] = {
		"Z",		/* length not a multiple of 4 */
		"Zg=",		/* length not a multiple of 4 */
		"Zm9vY",	/* length not a multiple of 4 */
		"Zm9v!A==", /* character outside the alphabet */
		"Zm 9",		/* whitespace is not allowed */
		"=Zm9",		/* padding at the start */
		"Z=g=",		/* padding in the middle of a group */
		"Zg==Zm8=", /* padding before the end of the input */
		"Z===",		/* too much padding */
	};
	for (size_t i = 0; i < sizeof(bad) / sizeof(bad[0]); i++) {
		char *got = decode64(bad[i]);
		check_str("decode64", bad[i], got, NULL);
		free(got);
	}
}

int main(void) {
	test_encode();
	test_decode();
	test_round_trip();
	test_decode_invalid();

	printf("%d/%d checks passed\n", checks - failures, checks);
	return failures == 0 ? EXIT_SUCCESS : EXIT_FAILURE;
}
