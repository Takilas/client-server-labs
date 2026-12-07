# Генерація тестового HLS без готового відео (потрібен ffmpeg у PATH)
New-Item -ItemType Directory -Force hls | Out-Null
ffmpeg -y -f lavfi -i "testsrc=duration=20:size=640x360:rate=25" -f lavfi -i "sine=frequency=440:duration=20" `
  -c:v libx264 -pix_fmt yuv420p -g 75 -c:a aac -hls_time 3 -hls_list_size 0 `
  -hls_segment_filename "hls/segment_%03d.ts" hls/playlist.m3u8
