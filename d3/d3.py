with open("inputs/d3.txt") as f:
    pts = {r + c * 1j for r, line in enumerate(f) for c, ch in enumerate(line.strip()) if ch == "#"}

p1 = p2 = 0



ds = [(b-a)*1j  for a in pts for b in pts if a != b and a+((b-a)*1j) in pts and b+(b-a)*1j in pts]
print(len(ds)/4)
for a in pts:
    for b in pts:
        if a == b:
            continue
        d = (b - a) * 1j
        if a + d in pts and b + d in pts:
            p2 += 1
            if d.real == 0 or d.imag == 0:
                p1 += 1

print(p1 // 4, p2 // 4)