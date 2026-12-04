@load base/protocols/conn
@load base/protocols/dns
@load base/protocols/http
@load base/frameworks/notice

redef Log::default_rotation_interval = 1hr;
