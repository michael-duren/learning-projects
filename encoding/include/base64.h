#ifndef BASE64_H
#define BASE64_H

/*
 * Encode a NUL-terminated string as base64.
 * Returns a malloc'd NUL-terminated string; caller frees.
 */
char *encode64(char *str);

/*
 * Decode a NUL-terminated base64 string.
 * Returns a malloc'd NUL-terminated string; caller frees.
 * Returns NULL on invalid input (bad length, bad character, misplaced '=').
 */
char *decode64(const char *str);

#endif
