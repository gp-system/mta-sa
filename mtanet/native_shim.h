#ifndef MTA_NEWGEN_NATIVE_SHIM_H
#define MTA_NEWGEN_NATIVE_SHIM_H

#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>

int load_wrapper(const char *path, char *error_buffer, size_t error_size);
int call_init(const char *net_path, const char *id_path, const char *ip, unsigned short port, unsigned int max_players, const char *name, unsigned long version, unsigned long version_type);
void call_start(unsigned short id);
void call_stop(unsigned short id);
void call_destroy(unsigned short id);
void call_send(unsigned short id, uint64_t client, unsigned char packet, unsigned short version, unsigned char *data, unsigned long size, unsigned char priority, unsigned char reliability);
void call_set_version(unsigned short id, uint64_t client, unsigned short version);
void call_info(unsigned short id, uint64_t client, char *serial, char *extra, char *version);
void call_ip(unsigned short id, uint64_t client, char *ip);
void close_wrapper(void);

#endif

