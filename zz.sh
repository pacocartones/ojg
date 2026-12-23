set +e
go build -o /tmp/oj ./cmd/oj || exit 1
export HOME=$(mktemp -d); W=$(mktemp -d); cd $W
P='[[set $.asm $.src.a]]'; I='{"a":[1,2]}'
echo "$P" > plan.sen; cp plan.sen @odd.sen
r(){ echo "ZZCMD oj $*"; /tmp/oj "$@" 2>&1 </dev/null | sed 's/^/   /'; echo "   exit ${PIPESTATUS[0]}"; }
r -i 0 -a "$P" "$I"
r -i 0 -sen -a "$P" "$I"
r -i 0 -sen -r -a "$P" "$I"
r -i 0 -r -a "$P" "$I"
r -i 0 -sen -c -a "$P" "$I"
r -p 80.3 -sen -a "$P" "$I"
r -i 0 -sen -a '[[set $.asm $.src.zz]]' "$I"
r -i 0 -sen -a '[[nofunc 1]]' "$I"
r -i 0 -a '[[nofunc 1]]' "$I"
r -i 0 -sen -a '[[set $.asm [gt 1 a]]]' "$I"
r -i 0 -sen -x '$.a[0]' -a "$P" "$I"
r -i 0 -x '$.a[0]' -a "$P" "$I"
r -i 0 -sen -o -a "$P" '{"a":{"x":null,"y":1}}'
r -i 0 -sen -d '$.a[0]' -a "$P" "$I"
r -i 0 -sen -m '(@.q == 1)' -a "$P" "$I"
r -i 0 -sen -z -a "$P" '{a:[1]}{a:[2]}'
r -i 0 -sen "$I"
r -i 0 -a plan.sen "$I"
r -i 0 -a @plan.sen "$I"
r -i 0 -a ' @plan.sen ' "$I"
r -i 0 -a @$W/plan.sen "$I"
r -i 0 -a @nofile "$I"
r -i 0 -a nofile "$I"
r -i 0 -a @ "$I"
r -i 0 -a @odd.sen "$I"
r -i 0 -a @@odd.sen "$I"
r -i 0 -a "" "$I"
r -i 0 -a "@$P" "$I"
echo '{"a":[1,2]}' > in.json; r -i 0 -sen -dig -x '$.a[*]' -a "$P" in.json
echo '{sen: true}' > $HOME/.oj-config.sen
echo "with config sen: true"; r -i 0 -a "$P" "$I"; r -i 0 -sen=false -a "$P" "$I"
echo "ZZLEADS"
rm $HOME/.oj-config.sen
printf '1// a\n2// b\n3\n' > s.sen; r -z s.sen
/tmp/oj -help-config 2>/dev/null | sed -n '/^{/,/^}/p' > doc.sen; r -i 0 -f doc.sen -html -sen "$I"
sed "s/#a40\">\"/#a40\">'/" doc.sen | sed 's/<span style="color:red">/<b>/; s/#04a/#123456/; s/pretty: 80.3.false//' > fixed.sen; r -i 0 -f fixed.sen -html -sen '{"a":null,"b":1}'
r -i 0 -f fixed.sen -html -c '{"a":null,"b":1}'
