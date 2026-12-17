// exec after a small fork so the Python sampler's resident set cannot become
// the assessment's pre-exec high-water mark in Linux wait4 accounting.
#include <errno.h>
#include <stdio.h>
#include <sys/resource.h>
#include <sys/wait.h>
#include <unistd.h>

int main(int argc, char **argv) {
    if (argc < 2) return 2;
    pid_t pid = fork();
    if (pid < 0) return 2;
    if (pid == 0) {
        execv(argv[1], argv + 1);
        _exit(127);
    }
    int status;
    struct rusage usage;
    while (wait4(pid, &status, 0, &usage) < 0) {
        if (errno != EINTR) return 2;
    }
    if (!WIFEXITED(status) || WEXITSTATUS(status)) return 1;
    printf("%ld %ld %ld\n", usage.ru_maxrss, usage.ru_inblock, usage.ru_oublock);
    return 0;
}
