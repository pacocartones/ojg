set +e
R=$(pwd)
for v in base:04a525f1e7032c8f466b957aee942564bc375eff fix:4fb107b20e3e69eeeb7c41d6c8d98cac5d1436ba qt:d06113609f5b8ab25cd61b2af0d5071dfc234214; do
  git worktree add -q /tmp/w-${v%%:*} ${v#*:}; (cd /tmp/w-${v%%:*} && go build -o /tmp/oj-${v%%:*} ./cmd/oj) &
done; wait
export HOME=/tmp/h; mkdir -p /tmp/h /tmp/c/@dir /tmp/c/dir; cd /tmp/c; echo '{}' > /tmp/h/.oj-config.sen
P='[[set $.asm $.src.a]]'; echo "$P" > plan.sen; echo "$P" > '@@two.sen'; echo "$P" > '[x.sen'; echo "$P" > ' sp.sen'; echo "$P" > dir2; mkdir @dir2
echo "$P" > sec.sen; echo '[[set $.asm 9]]' > @sec.sen; chmod 000 @sec.sen; : > empty.sen; echo '{a:1}' > obj.sen; echo '[[set $.asm 7]]' > @bad.sen; echo '[[' > bad.sen; echo '[[' > @worse.sen; echo "$P" > worse.sen
I='{"a":[1,2]}'
run() { for v in base fix; do o=$("/tmp/oj-$v" -i 0 "$@" 2>&1 </tmp/in); printf 'CP %-4s exit=%s %s | %s\n' $v $? "$*" "$(echo "$o" | tr '\n' '~')"; done; }
echo "$I" > /tmp/in
for a in '' ' ' '@' '@@' '@plan.sen' ' @plan.sen ' '@ plan.sen' '@@two.sen' '@@@two.sen' '[x.sen' '@[x.sen' '@[[set $.asm 1]]' '@dir' '@dir2' '@sec.sen' '@empty.sen' '@obj.sen' '@bad.sen' '@worse.sen' './plan.sen' '@./plan.sen' '@/tmp/c/plan.sen' '@none'; do run -a "$a"; run -sen -a "$a"; done
printf '{"a":[1]} {"b":2} {"a":3}' > /tmp/in
run -a "$P"; run -sen -a "$P"; run -sen -r -a "$P"; run -r -a "$P"; run -sen -a "$P" -m '(@.a == 3)'; run -sen -a "$P" -d '$.a'; run -sen -p 80.3 -a "$P"; run -sen -o -a '[[set $.asm {x:"" y:null z:1}]]'; run -o -a '[[set $.asm {x:"" y:null z:1}]]'; run -sen -r; run -sen -a "$P" -x '$.a' -w; run -sen -s -a '[[set $.asm {b:1 a:2}]]'
echo "{sen: true indent: 0}" > /tmp/h/.oj-config.sen; run -a "$P"; run -a '@plan.sen'; echo '{}' > /tmp/h/.oj-config.sen
q() { for v in base qt; do o=$(printf '%s' "$1" | /tmp/oj-$v -i 0 "${@:2}" 2>&1); printf 'QT %-4s exit=%s %s :: %s | %s\n' $v $? "$1" "${*:2}" "$(echo "$o" | tr '\n' '~')"; done; }
for d in '{"msg":"it'"'"'s","n":1}' "{msg:'abc\" n:1}" '{"msg":"5'"'"' 6\"","n":1}' "{\"a\":\"don't\",\"msg\":\"x\"}" "{msg:'x' n:\"y\"}" "[\"it's\"]"; do q "$d" -z -dig -x '$.msg'; q "$d" -z -dig -x '$.n' -x '$.msg'; q "$d" -z -x '$.msg'; q "$d" -dig -x '$.msg'; done
true
