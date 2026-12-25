import std/[strutils, unicode, sequtils]

proc hey*(s: string): string =
  let remark = s.strip()
  let runes = remark.toRunes()
  let isShout = runes.any(isAlpha) and not runes.any(isLower)
  let isQuestion = remark.endsWith("?")

  if remark == "":
    "Fine. Be that way!"
  elif isShout and isQuestion:
    "Calm down, I know what I'm doing!"
  elif isShout:
    "Whoa, chill out!"
  elif isQuestion:
    "Sure."
  else:
    "Whatever."

when isMainModule:
  echo hey("WHAT'S GOING ON?")
