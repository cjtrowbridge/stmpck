# Lofi radio

The shared offline station streams **Public Domain Lofi** by HoliznaCC0. The embedded album has 16 distinct recordings. The download numbers the same recording of *Lucid* twice. The 32 kbps variable-rate Opus files preserve the approved tabletop-radio tone with a mono downmix, a 110 Hz high-pass, a 5.5 kHz low-pass and a 24 kHz sample rate. The Go player reads one packet at a time and shuffles all tracks before repeating.

[Album and artist](https://freemusicarchive.org/music/holiznacc0/public-domain-lofi) · [CC0 1.0 Universal dedication](https://creativecommons.org/publicdomain/zero/1.0/)

To reproduce a track from the source MP3, run:

```sh
ffmpeg -i input.mp3 -map 0:a:0 -map_metadata -1 -af 'aformat=channel_layouts=mono,highpass=f=110,lowpass=f=5500' -ar 24000 -c:a libopus -b:a 32k -metadata artist=HoliznaCC0 -metadata title="Track title" "01 Track title.opus"
```
