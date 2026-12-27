go build -o /tmp/ojbin ./cmd/oj || exit 1
D=$(mktemp -d); export HOME=$D/home; mkdir -p $D/home $D/w; cd $D/w
printf '{sen: true}' > ../my.sen
printf '{color: true}' > ../color.sen
printf '{format: {indent: 4}}' > ../indent.sen
printf '{sen: tr' > ../bad.sen
r(){ n=$1; shift; o=$(/tmp/ojbin "$@" 2>&1 | sed "s#$D#DIR#g" | cat -v | tr '\n' '~'); printf '%s\t%s\n' "$n" "$o"; }
clean(){ rm -f .oj-config.* ../home/.oj-config.*; }
I='{"a":true}'
printf '' > ../empty.sen; printf '// nothing\n' > ../comment.sen; printf '[1]' > ../list.sen; printf '{}' > ../map.sen; printf '{colors: {key: red}}' > ../key.sen
for c in none sen; do
 clean; [ $c = sen ] && printf '{sen: true}' > ../home/.oj-config.sen
 for f in empty comment list map; do r "home $c, -f $f file" -f ../$f.sen "$I"; done
 r "home $c, -f with an empty name" -f "" "$I"
done
clean; printf '{color: true}' > ../home/.oj-config.sen; r "home color, -f red key only" -f ../key.sen "$I"
