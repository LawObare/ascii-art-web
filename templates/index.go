<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <title>ASCII Art Web UI</title>
    <link rel="stylesheet" href="/static/style.css">
</head>
<body>
        <h1>ASCII Art Generator</h1>

        <form action="/ascii-art" method="POST">
        <label for="text"><strong>Text Input:</strong></label>
        <textarea id="text" name="text" placeholder="Type something... Use Enter key for multiple lines." >{{.Input}}</textarea>

        <div class="options-group">
            <strong>Banner Font:</strong>
            <label class="radio-btn">
                <input type="radio" name="banner" value="standard" {{if or (eq .Banner "standard") (not .Banner)}}checked{{end}}> Standard
            </label>
            <label class="radio-btn">
                <input type="radio" name="banner" value="shadow" {{if eq .Banner "shadow"}}checked{{end}}> Shadow
            </label>
            <label class="radio-btn">
                <input type="radio" name="banner" value="thinkertoy" {{if eq .Banner "thinkertoy"}}checked{{end}}> Thinkertoy
            </label>
        </div>

        <button type="submit">Convert to ASCII</button>
    </form>

    {{if .Result}}
    <h2>Generated Banner Output:</h2>
    <pre>{{.Result}}</pre>
    {{end}}
</body>
</html>

