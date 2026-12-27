go build -o /tmp/ojbin ./cmd/oj || exit 1
D=$(mktemp -d); export HOME=$D/home; mkdir -p $D/home $D/w; cd $D/w
printf '{sen: true}' > ../my.sen
printf '{color: true}' > ../color.sen
printf '{format: {indent: 4}}' > ../indent.sen
printf '{sen: tr' > ../bad.sen
r(){ n=$1; shift; o=$(/tmp/ojbin "$@" 2>&1 | sed "s#$D#DIR#g" | cat -v | tr '\n' '~'); printf '%s\t%s\n' "$n" "$o"; }
clean(){ rm -f .oj-config.* ../home/.oj-config.*; }
I='{"a":true}'
clean
r "no config, no -f" "$I"
r "no config, -f sen" -f ../my.sen "$I"
r "no config, -f missing file" -f ../none.sen "$I"
r "no config, -f broken file" -f ../bad.sen "$I"
r "no config, -f -" -f - "$I"
for w in home/.oj-config.sen home/.oj-config.json w/.oj-config.sen w/.oj-config.json; do
 clean; printf '{"color":false}' > ../$w
 r "$w without sen, -f sen" -f ../my.sen "$I"
done
clean; printf '{sen: false}' > ../home/.oj-config.sen; r "home sen false, -f sen" -f ../my.sen "$I"
clean; printf '{sen: tr' > ../home/.oj-config.sen; r "home broken, -f sen" -f ../my.sen "$I"
clean; : > ../home/.oj-config.sen; r "home empty, -f sen" -f ../my.sen "$I"
clean; printf '{color: false}' > ../home/.oj-config.sen; r "home color false, -f color" -f ../color.sen "$I"
clean; printf '{format: {indent: 0}}' > ../home/.oj-config.sen; r "home indent 0, -f indent 4" -f ../indent.sen "$I"
clean; printf '{sen: true}' > ../home/.oj-config.sen
r "home sen, no -f" "$I"
r "home sen, -f -" -f - "$I"
r "home sen, -f indent 4" -f ../indent.sen "$I"
r "home sen, -f sen, -sen=false" -f ../my.sen -sen=false "$I"
r "home sen, -f sen after the input" "$I" -f ../my.sen
r "home sen, -f missing file" -f ../none.sen "$I"
clean; printf '{sen: true format: {indent: 0}}' > ../home/.oj-config.sen; r "home sen and indent 0, -f sen" -f ../my.sen "$I"
clean; printf '{color: true colors: {key: red}}' > ../home/.oj-config.sen; r "home color and red key, -f color" -f ../color.sen "$I"
clean; printf '{sen: true}' > .oj-config.sen; printf '{color: true}' > ../home/.oj-config.sen; r "folder sen, home color, no -f" "$I"
