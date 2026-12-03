// Minimal arc4random family for glibc < 2.36 (Ubuntu 22.04), built on
// getrandom(2) which jammy provides. Linked into the bundled JPEG XL libs
// whose upstream code calls arc4random on glibc >= 2.36.
#include <stdint.h>
#include <sys/random.h>
#include <sys/types.h>

static void fill(void *buf, size_t n) {
    unsigned char *p = (unsigned char *)buf;
    while (n) {
        ssize_t r = getrandom(p, n, 0);
        if (r <= 0) break;
        p += (size_t)r;
        n -= (size_t)r;
    }
}

uint32_t arc4random(void) {
    uint32_t v = 0;
    fill(&v, sizeof v);
    return v;
}

void arc4random_buf(void *buf, size_t n) { fill(buf, n); }

uint32_t arc4random_uniform(uint32_t upper_bound) {
    uint32_t min = -upper_bound % upper_bound;
    uint32_t v;
    do { fill(&v, sizeof v); } while (v < min);
    return v % upper_bound;
}
