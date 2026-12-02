#include <stdlib.h>
#include <stdio.h>

#define MAX_MSG_LENGTH 1024

extern void gopanic(char* cmsg);

void __assert_rtn(const char* assert_func, const char* filename, int line, const char* expr)
{
    char* buf = (char*)malloc(MAX_MSG_LENGTH);
    if (buf != NULL) {
        snprintf(buf, MAX_MSG_LENGTH, "%s:%d:4: error: assertion \"%s\" failed in function %s\n",
                 filename, line, expr, assert_func ? assert_func : "<unknown>");
        gopanic(buf);
    }
    abort();
}

void init_panic_handler() {
    // Handled via __assert_rtn override on macOS.
}
