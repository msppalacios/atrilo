// Loaded into Atrilo's server by mac/test/app.sh: every copy the server makes of
// itself hangs, as Apple's libraries can make one do (go.dev/issue/56784).
// Atrilo must not notice, because it never makes one.
#include <pthread.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>

static void hang(void) {
  write(2, "STUCK: a copy hangs\n", 20);
  for (;;) pause();
}

__attribute__((constructor)) static void set(void) {
  dprintf(2, "STUCK: loaded into %s\n", getprogname());
  if (!strcmp(getprogname(), "atrilo")) pthread_atfork(NULL, NULL, hang);
}
