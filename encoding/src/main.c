#include <stdio.h>
#include <stdlib.h>

#include "base64.h"

int main(void) {
	printf("Hello from encoding!\n");
	char *mystr = "my str hello";
	char *enc = encode64(mystr);

	printf("encoded: %s\n", enc);
	free(enc);

	return 0;
}
