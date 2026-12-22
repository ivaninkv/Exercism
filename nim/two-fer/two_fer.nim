proc twoFer*(name = ""): string =
  "One for " & (if name == "": "you" else: name) & ", one for me."
