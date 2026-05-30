-- Script template to get started in emulators supporting lua extensions like bizhawk

-- Helper
local function encode_json(o)
    if type(o) == "string" then
        return '"' .. o .. '"'
    elseif type(o) == "number" then
        return tostring(o)
    elseif type(o) == "boolean" then
        return tostring(o)
    elseif type(o) == "table" then
        local parts = {}
        for k, v in pairs(o) do
            parts[#parts + 1] = '"' .. k .. '":' .. encode_json(v)
        end
        return "{" .. table.concat(parts, ",") .. "}"
    else
        return "null"
    end
end

local url = "http://127.0.0.1:8091/<slug>" -- <slug> needs to match the slug you configured in plugin.json

local is_windows = package.config:sub(1, 1) == "\\"

-- TODO: Pull the detection out of this function, so we only need to do it once
local function send_to_dormin(tbl)
    local message = {
        payload = tbl
    }
    local body = encode_json(message)
    local cmd = nil
    if is_windows then
        -- Note double quotes and escaping
        cmd = string.format('curl -s -S -X POST -H "Content-Type: application/json" --data-binary "%s" "%s" > nul 2>&1',
            body:gsub('"', '\\"'), url)
    else
        -- Use single-quoted JSON to avoid shell interpolation
        local safe = body:gsub("'", "'\\''")
        cmd = string.format(
            "curl -s -S -X POST -H 'Content-Type: application/json' --data-binary '%s' '%s' > /dev/null 2>&1",
            safe, url)
    end
    os.execute(cmd)
end

-- SCRIPT

-- Add your scripting here to extract data from the emulator and send it to the backend via send_to_dormin
