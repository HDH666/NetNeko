#include <stdint.h>
#include <stdlib.h>
#include <sys/sysctl.h>
#include <net/if.h>
#include <net/if_mib.h>
#include <stddef.h>
#include <time.h>
#include <string.h>
#include <errno.h>

enum {
    flagsOffset = offsetof(struct ifmibdata, ifmd_flags),
    rxOffset = offsetof(struct ifmibdata, ifmd_data.ifi_ibytes),
    txOffset = offsetof(struct ifmibdata, ifmd_data.ifi_obytes)
};
static int snapshot(void *buf,size_t *size) {
    int mib[] = {CTL_NET, PF_LINK, NETLINK_GENERIC, IFMIB_IFALLDATA, 0, IFDATA_GENERAL};
    return sysctl(mib, 6, buf, size, NULL, 0) ? errno : 0;
}
static uint64_t continuousTime(void) {
    return clock_gettime_nsec_np(CLOCK_MONOTONIC);
}
void *drawRates(const char *,const char *,const char *,const char *,int *);
void loginError(const char *);
