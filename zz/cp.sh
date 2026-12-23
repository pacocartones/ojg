# usage: cp.sh <oj binary>
OJ=$1; W=$(mktemp -d); export HOME=$W/home; mkdir -p $HOME $W/w; cd $W/w
P='[[set $.asm $.src.a]]'; Q='[[set $.asm [reverse $.src.a]]]'; I='{"a":[1,2]}'
echo "$P" > plan.sen; echo "$P" > @odd.sen; echo "$P" > both.sen; echo "$Q" > @both.sen; mkdir @dir; echo "$P" > dir; echo "$P" > @noread.sen; echo "$P" > noread.sen; chmod 000 @noread.sen
printf '[ // the plan\n [set $.asm $.src.a]\n]\n' > commented.sen; echo "$I" > in.json; echo '{}' > obj.sen; : > empty.sen
r(){ echo "ZZ oj $*" | sed "s#$W#W#g"; timeout 10 $OJ -i 0 "$@" 2>&1 </dev/null | sed "s#$W#W#g; s/^/   /"; echo "   exit ${PIPESTATUS[0]}"; }
for a in plan.sen @plan.sen @odd.sen @@odd.sen ./@odd.sen @./@odd.sen both.sen @both.sen @dir @noread.sen @nofile nofile @ @@ "@ plan.sen" commented.sen @commented.sen @obj.sen @empty.sen "@$W/w/plan.sen" "@$P" "$P" "[]" "{}"; do r -a "$a" "$I"; r -sen -a "$a" "$I"; done
for o in "-s" "-t" "-b" "-c" "-html" "-html -c" "-safe" "-o" "-mongo" "-z" "-p 80.3" "-conv nano" "-discover" "-r" "-r -s" "-w" "-w -x a" "-x a" "-dig -x a" "-d a[0]" "-m (@.a[0]==1)" "-m (@.a[0]==9)" "-r -m (@.a[0]==9)"; do r $o -a "$P" "$I"; r -sen $o -a "$P" "$I"; r -sen $o "$I"; done
r -sen -a "$P" in.json in.json; r -sen -r -a "$P" in.json in.json
echo "ZZ stdin"; $OJ -i 0 -sen -a @plan.sen < in.json
r -sen -z -a '[[set $.asm $.src.b]]' '{b:1}{a:2}'; r -z -a '[[set $.asm $.src.b]]' '{b:1}{a:2}'
r -sen -a '[[set $.asm.x $.src.a][set $.keep 1]]' -r "$I"
echo '{sen: true}' > .oj-config.sen; echo "ZZ with sen: true"; r -a @plan.sen "$I"; r -f - -a @plan.sen "$I"; r -sen=false -a @plan.sen "$I"; r "$I"
