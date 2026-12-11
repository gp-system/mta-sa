//go:build linux && cgo

#include "native_shim.h"

#include <dlfcn.h>
#include <stdio.h>

typedef void (*packet_callback_t)(unsigned char, uint64_t, char*, unsigned long, bool, unsigned int);
typedef int (*init_fn)(const char*, const char*, const char*, unsigned short, unsigned int, const char*, packet_callback_t, unsigned long, unsigned long);
typedef void (*id_fn)(unsigned short);
typedef void (*send_fn)(unsigned short, uint64_t, unsigned char, unsigned short, unsigned char*, unsigned long, unsigned char, unsigned char);
typedef void (*version_fn)(unsigned short, uint64_t, unsigned short);
typedef void (*info_fn)(unsigned short, uint64_t, char*, char*, char*);
typedef void (*ip_fn)(unsigned short, uint64_t, char*);
typedef unsigned long (*wrapper_abi_fn)(void);

extern void goMTAPacketCallback(unsigned char, uint64_t, char*, unsigned long, bool, unsigned int);

static void *wrapper_handle;
static void *cpp_runtime_handle;
static init_fn wrapper_init;
static id_fn wrapper_start;
static id_fn wrapper_stop;
static id_fn wrapper_destroy;
static send_fn wrapper_send;
static version_fn wrapper_set_version;
static info_fn wrapper_info;
static ip_fn wrapper_ip;
static wrapper_abi_fn wrapper_bitstream_abi;

static void packet_bridge(unsigned char packet_id, uint64_t address, char *payload, unsigned long size, bool has_ping, unsigned int ping) {
	goMTAPacketCallback(packet_id, address, payload, size, has_ping, ping);
}

int load_wrapper(const char *path, char *error_buffer, size_t error_size) {
	// Slipe's published Linux wrapper is linked with gcc instead of g++, so its
	// ELF metadata does not declare libstdc++. Load it globally before resolving
	// the wrapper's C++ ABI symbols. The MTA net module needs the same runtime.
	cpp_runtime_handle = dlopen("libstdc++.so.6", RTLD_NOW | RTLD_GLOBAL);
	if (!cpp_runtime_handle) {
		snprintf(error_buffer, error_size, "load libstdc++.so.6: %s", dlerror());
		return -1;
	}
	wrapper_handle = dlopen(path, RTLD_NOW | RTLD_LOCAL);
	if (!wrapper_handle) {
		snprintf(error_buffer, error_size, "%s", dlerror());
		return -1;
	}
#define LOAD_SYMBOL(target, name) do { \
	target = (void*)dlsym(wrapper_handle, name); \
	if (!target) { snprintf(error_buffer, error_size, "missing symbol %s", name); return -2; } \
} while (0)
	LOAD_SYMBOL(wrapper_init, "initNetWrapper");
	LOAD_SYMBOL(wrapper_start, "startNetWrapper");
	LOAD_SYMBOL(wrapper_stop, "stopNetWrapper");
	LOAD_SYMBOL(wrapper_destroy, "destroyNetWrapper");
	LOAD_SYMBOL(wrapper_send, "sendPacket");
	LOAD_SYMBOL(wrapper_set_version, "setSocketVersion");
	LOAD_SYMBOL(wrapper_info, "getClientSerialAndVersion");
	LOAD_SYMBOL(wrapper_ip, "getPlayerIp");
#undef LOAD_SYMBOL
	wrapper_bitstream_abi = (wrapper_abi_fn)dlsym(wrapper_handle, "wrapperBitStreamABI");
	return 0;
}

int call_init(const char *net_path, const char *id_path, const char *ip, unsigned short port, unsigned int max_players, const char *name, unsigned long version, unsigned long version_type) {
	if (version >= 0x0ad && (!wrapper_bitstream_abi || wrapper_bitstream_abi() < 0x0ad)) return -1008;
	return wrapper_init(net_path, id_path, ip, port, max_players, name, packet_bridge, version, version_type);
}
void call_start(unsigned short id) { wrapper_start(id); }
void call_stop(unsigned short id) { wrapper_stop(id); }
void call_destroy(unsigned short id) { wrapper_destroy(id); }
void call_send(unsigned short id, uint64_t client, unsigned char packet, unsigned short version, unsigned char *data, unsigned long size, unsigned char priority, unsigned char reliability) {
	wrapper_send(id, client, packet, version, data, size, priority, reliability);
}
void call_set_version(unsigned short id, uint64_t client, unsigned short version) { wrapper_set_version(id, client, version); }
void call_info(unsigned short id, uint64_t client, char *serial, char *extra, char *version) { wrapper_info(id, client, serial, extra, version); }
void call_ip(unsigned short id, uint64_t client, char *ip) { wrapper_ip(id, client, ip); }
void close_wrapper(void) {
	if (wrapper_handle) dlclose(wrapper_handle);
	wrapper_handle = NULL;
	wrapper_bitstream_abi = NULL;
	if (cpp_runtime_handle) dlclose(cpp_runtime_handle);
	cpp_runtime_handle = NULL;
}
