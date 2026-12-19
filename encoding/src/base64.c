#include "base64.h"

#include <stdint.h>
#include <stdlib.h>
#include <string.h>

static const char b64_table[] =
	"ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/";

char *encode64(char *str) {
	size_t n = strlen(str);
	size_t out_len = 4 * ((n + 2) / 3);
	char *out = malloc(out_len + 1);

	size_t pos = 0;
	for (size_t i = 0; i < n; i += 3) {
		int64_t group_key = 0;
		for (size_t j = 0; j < 3; j++) {
			// assign each byte
			group_key <<= 8;
			if (i + j < n) {
				group_key |= (unsigned char)str[i + j];
			}
		}

		out[pos++] = b64_table[(group_key >> 18) & 0x3F];
		out[pos++] = b64_table[(group_key >> 12) & 0x3F];
		out[pos++] = (i + 1 < n) ? b64_table[(group_key >> 6) & 0x3F] : '=';
		out[pos++] = (i + 2 < n) ? b64_table[group_key & 0x3F] : '=';
	}
	out[pos] = '\0';

	return out;
}

// {"foo", "Zm9v"},
//
// 01101111
//
static int b64_value(char c) {
	if (c >= 'A' && c <= 'Z')
		return c - 'A';
	if (c >= 'a' && c <= 'z')
		return c - 'a' + 26;
	if (c >= '0' && c <= '9')
		return c - '0' + 52;
	if (c == '+')
		return 62;
	if (c == '/')
		return 63;
	return -1;
}

// for each 4 chars take convert its 6 bits from a base 64 character to
// its int representation then or them together to get the original 24 bits
// then take each byte to convert to 1-3 characters depending on how many remian
char *decode64(const char *str) {
	size_t n = strlen(str);
	if (n % 4 != 0)
		return NULL;

	size_t pad = 0;
	if (n >= 1 && str[n - 1] == '=')
		pad++;
	if (n >= 2 && str[n - 2] == '=')
		pad++;

	size_t out_len = (n / 4) * 3 - pad;
	char *out = malloc(out_len + 1);
	if (!out)
		return NULL;

	size_t pos = 0;
	for (size_t i = 0; i < n; i += 4) {
		uint32_t group_key = 0;
		for (size_t j = 0; j < 4; j++) {
			char c = str[i + j];
			int v = (c == '=') ? 0 : b64_value(c);
			if (v < 0) {
				free(out);
				return NULL;
			}
			group_key = (group_key << 6) | (uint32_t)v;
		}

		out[pos++] = (char)((group_key >> 16) & 0xFF);
		if (str[i + 2] != '=')
			out[pos++] = (char)((group_key >> 8) & 0xFF);
		if (str[i + 3] != '=')
			out[pos++] = (char)(group_key & 0xFF);
	}
	out[pos] = '\0';

	return out;
}
