# pricehub dev stack, run by gaffa (https://github.com/oryon-dominik/interstellar-gaffa).
# Start it with: scripts/dev.sh dev [svc...] [-i]
#
# Every line goes through scripts/dev.sh, so build, watch, env and ports stay in
# its service table. Lines are plain `bash ...` commands so they parse the same
# in gaffa's default shell everywhere (pwsh on Windows, sh on Unix); dev.sh puts
# its own bash first on PATH. Do not pass gaffa --shell bash on Windows: gaffa
# 2026.11.1 then drops the arguments after the script name.
# alertbot is opt-in: scripts/dev.sh dev db core alertbot
db: bash scripts/dev.sh _svc db
core: bash scripts/dev.sh _svc core
dashboard: bash scripts/dev.sh _svc dashboard
collector: bash scripts/dev.sh _svc collector
alertbot: bash scripts/dev.sh _svc alertbot
