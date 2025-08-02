#! /bin/sh

for i in {1..20};
    do curl -s http://localhost/ | jq .server_id;
done