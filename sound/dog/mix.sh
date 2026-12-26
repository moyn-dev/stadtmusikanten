#!/bin/bash
# Lays voices, music and effects on the clock of the dog scene, and writes the jaw table for the picture.
set -euo pipefail
cd "$(dirname "$0")"
END=34.2
FRAMES=411
SCENE=../../film/dog_voices.blood
# Where each take starts, in seconds. The takes keep their natural gaps.
N1=1.6 E1=8.94 H1=11.62 E2=20.8 H2=26.44
MARCH=29.13
ms() { awk -v s="$1" 'BEGIN{printf "%d", s*1000}'; }
place() { # out, then pairs of file and start
  local out=$1; shift; local in=() f="" n=0 mix=""
  while (($#)); do in+=(-i "tracks/$1.wav"); f+="[$n]adelay=$(ms "$2"):all=1[s$n];"; mix+="[s$n]"; n=$((n+1)); shift 2; done
  ffmpeg -v error -y "${in[@]}" -filter_complex "$f${mix}amix=inputs=$n:normalize=0:duration=longest,apad,atrim=0:$END" "tracks/$out.wav"
}
# One track per line, cut where the recording says the speaker changes.
cut_line() { # name, segment
  local a b; read -r a b < <(jq -r --argjson i "$2" '.voice_segments[$i] | "\(.start_time_seconds) \(.end_time_seconds)"' takes/dog.json)
  ffmpeg -v error -y -i takes/dog.wav -af "atrim=$(awk -v a="$a" 'BEGIN{print (a>0.05)?a-0.05:0}'):$(awk -v b="$b" 'BEGIN{print b-0.05}'),asetpts=PTS-STARTPTS,afade=t=in:d=0.012,areverse,afade=t=in:d=0.03,areverse" "tracks/$1.wav"
}
cut_line n1 0; cut_line e1 1; cut_line h1 2; cut_line e2 3; cut_line h2 4
place narrator n1 $N1
place donkey e1 $E1 e2 $E2
place dog h1 $H1 h2 $H2

# Jaw opening from loudness, one value per pose (12 a second).
jaw() {
  ffmpeg -v error -i "tracks/$2.wav" -af "asetnsamples=4000,astats=metadata=1:reset=1,ametadata=print:key=lavfi.astats.Overall.RMS_level:file=-" -f null - |
  awk -F= -v name="$1" -v n=$FRAMES '/RMS_level/{db=$2; if(db=="-inf"||db<-60)db=-60; u=(db+34)/20; if(u<0)u=0; if(u>1)u=1; a[k++]=u}
    END{printf "pub const %s: [f32; %d] = [", name, n; for(i=0;i<n;i++) printf "%s%.2f", (i?", ":""), (i<k?a[i]:0); print "]"}'
}
{ echo "/// Jaw opening per pose, measured from the recordings. Written by sound/dog/mix.sh."
  echo "namespace bloodshot.stadtmusikanten"; echo
  jaw DONKEY_JAW donkey; jaw DOG_JAW dog; } > "$SCENE"

# Four single hoof steps, half a second apart, looped for a walk.
ffmpeg -v error -y -i raw/hooves.mp3 -filter_complex "[0]asplit=4[a][b][c][d];
 [a]atrim=0.22:0.72,asetpts=PTS-STARTPTS[a1];[b]atrim=1.26:1.76,asetpts=PTS-STARTPTS[b1];
 [c]atrim=2.36:2.86,asetpts=PTS-STARTPTS[c1];[d]atrim=3.26:3.76,asetpts=PTS-STARTPTS[d1];
 [a1][b1][c1][d1]concat=n=4:v=0:a=1,aloop=loop=3:size=88200" tracks/steps.wav

ST="aresample=48000,aformat=channel_layouts=stereo"
ffmpeg -v error -y -i tracks/narrator.wav -i tracks/donkey.wav -i tracks/dog.wav -i raw/bed.mp3 -i raw/march.mp3 \
 -i raw/birds.mp3 -i raw/pant.mp3 -i raw/bark.mp3 -i raw/jump.mp3 -i tracks/steps.wav -i tracks/steps.wav -filter_complex "
 [0]volume=2.6dB,highpass=f=70,pan=stereo|c0=c0|c1=c0[n];
 [1]volume=0.2dB,highpass=f=60,pan=stereo|c0=1.0*c0|c1=0.78*c0[e];
 [2]volume=0.2dB,highpass=f=70,pan=stereo|c0=0.78*c0|c1=1.0*c0[h];
 [n][e][h]amix=inputs=3:normalize=0,asplit=2[vox][key];
 [3]$ST,volume=-5dB,atrim=0:26.45,afade=t=in:d=0.3,afade=t=out:st=25.6:d=0.85,apad,atrim=0:$END[bed0];
 [bed0][key]sidechaincompress=threshold=0.03:ratio=5:attack=25:release=420:makeup=1[bed];
 [4]$ST,volume=-3dB,adelay=$(ms $MARCH):all=1,atrim=0:$END,afade=t=out:st=32.7:d=1.5[march];
 [5]$ST,volume=1dB,aloop=loop=1:size=1440000,atrim=0:$END,afade=t=in:d=0.4,afade=t=out:st=33.2:d=1[birds];
 [6]$ST,volume=2dB,atrim=0:6,afade=t=in:d=0.6,afade=t=out:st=5.2:d=0.8,adelay=4200:all=1[pant];
 [7]$ST,volume=-7dB,atrim=0:1.2,adelay=30100:all=1[bark];
 [8]$ST,volume=-2dB,adelay=28700:all=1[jump];
 [9]$ST,volume=2dB,atrim=0:4.0,afade=t=in:d=1.4,adelay=400:all=1[walk1];
 [10]$ST,volume=0dB,atrim=0:3.6,afade=t=out:st=2.2:d=1.4,adelay=30600:all=1[walk2];
 [vox][bed][march][birds][pant][bark][jump][walk1][walk2]amix=inputs=9:normalize=0:duration=longest,atrim=0:$END[out]" -map "[out]" -ar 48000 -c:a pcm_f32le tracks/premix.wav
I=$(ffmpeg -hide_banner -i tracks/premix.wav -af ebur128 -f null - 2>&1 | awk '/^ +I:/{v=$2} END{print v}')
G=$(awk -v i="$I" 'BEGIN{printf "%.2f", -16-i}')
ffmpeg -v error -y -i tracks/premix.wav -af "volume=${G}dB,alimiter=limit=0.80:attack=4:release=60:level=false" -ar 48000 -c:a pcm_s16le mix.wav
echo "premix $I LUFS, gain $G dB"
ffmpeg -hide_banner -i mix.wav -af ebur128=peak=true -f null - 2>&1 | grep -E '^ +(I|LRA|Peak):'
