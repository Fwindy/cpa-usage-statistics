#include <dlfcn.h>
#include <signal.h>
#include <stdio.h>
#include "usage-statistics.h"

int main(int argc, char **argv) {
    if (argc != 2) {
        return 1;
    }

    // A nonempty host mask exercises cgo's signal-mask conversion during dlopen.
    struct sigaction action = {.sa_handler = SIG_IGN};
    sigfillset(&action.sa_mask);
    if (sigaction(SIGUSR1, &action, NULL) != 0) {
        perror("sigaction");
        return 1;
    }

    void *library = dlopen(argv[1], RTLD_NOW | RTLD_LOCAL);
    if (library == NULL) {
        fprintf(stderr, "dlopen: %s\n", dlerror());
        return 1;
    }
    int (*init)(cliproxy_host_api *, cliproxy_plugin_api *) = dlsym(library, "cliproxy_plugin_init");
    if (init == NULL) {
        fprintf(stderr, "dlsym: %s\n", dlerror());
        return 1;
    }

    cliproxy_host_api host = {.abi_version = 1};
    cliproxy_plugin_api plugin = {0};
    if (init(&host, &plugin) != 0 || plugin.abi_version != host.abi_version) {
        fputs("plugin initialization failed\n", stderr);
        return 1;
    }
    if (plugin.shutdown != NULL) {
        plugin.shutdown();
    }
    return 0;
}
