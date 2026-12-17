#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, offline, deterministic).

Reflects the real UI: royal-violet dark glass, automation queue lane on the
left, message-draft / checklist card on the right.
"""
import os
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
ACCENT = (168, 85, 247)
ACCENT2 = (217, 70, 239)
PINK = (219, 39, 119)
INDIGO = (99, 102, 241)


def font(size, bold=False):
    p = "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold else \
        "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
    return ImageFont.truetype(p, size) if os.path.exists(p) else ImageFont.load_default()


def frame(t=0.0):
    W, H = 1200, 750
    img = Image.new("RGB", (W, H), (18, 8, 38))
    d = ImageDraw.Draw(img, "RGBA")
    for y in range(H):
        d.line([(0, y), (W, y)], fill=(int(18 + 14 * y / H), int(8 + 6 * y / H), int(38 + 30 * y / H)))
    d.ellipse([-200, -240, 420, 320], fill=ACCENT + (60,))
    d.ellipse([840, 430, 1380, 920], fill=ACCENT2 + (45,))
    # header pills
    d.rounded_rectangle([48, 36, 580, 92], 28, fill=(255, 255, 255, 18), outline=(196, 181, 253, 110))
    d.text((72, 50), "ARA 1248 · Supplier Assistant", font=font(25, True), fill=(243, 239, 255))
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = 930 + i * 72
        d.rounded_rectangle([x, 36, x + 60, 92], 28, fill=ACCENT if i == 0 else (255, 255, 255, 20))
        d.text((x + 16, 52), lab, font=font(20, True), fill=(255, 255, 255) if i == 0 else (221, 214, 254))
    d.text((52, 116), "Automation queue · draft orders", font=font(30, True), fill=(243, 239, 255))
    # KPI strip
    kpis = [("ITEMS", "6"), ("IN QUEUE", "4"), ("URGENT", "2"), ("EST. TOTAL", "2898.60")]
    for i, (lab, val) in enumerate(kpis):
        x = 48 + i * 278
        d.rounded_rectangle([x, 166, x + 258, 248], 22, fill=(255, 255, 255, 16), outline=(196, 181, 253, 80))
        d.text((x + 20, 178), lab, font=font(16, True), fill=(196, 181, 253))
        d.text((x + 20, 202), val, font=font(34, True), fill=(255, 255, 255))
    # queue lane (left)
    d.rounded_rectangle([48, 272, 660, 702], 28, fill=(255, 255, 255, 14), outline=(196, 181, 253, 80), width=2)
    jobs = [("Coffee beans 1 kg", "URGENT", PINK, 0.38), ("Nitrile gloves (box)", "URGENT", PINK, 0.44),
            ("Detergent 5 L", "DUE SOON", ACCENT, 0.90), ("Toner cartridge", "RECURRING", INDIGO, 1.0)]
    sel = int(t * 4) % 4
    for i, (name, tag, col, pct) in enumerate(jobs):
        y = 296 + i * 100
        # dashed conveyor
        for yy in range(y + 6, y + 96, 22):
            d.line([(92, yy), (92, yy + 12)], fill=ACCENT + (220,), width=5)
        r = 10 + (3 if i == sel else 0)
        d.ellipse([92 - r, y + 34 - r, 92 + r, y + 34 + r], fill=col, outline=(237, 233, 254), width=3)
        fill = (76, 29, 149, 230) if i == sel else (30, 12, 64, 210)
        d.rounded_rectangle([122, y, 632, y + 86], 18, fill=fill,
                            outline=ACCENT2 if i == sel else (196, 181, 253, 90), width=3 if i == sel else 1)
        d.text((144, y + 14), name, font=font(22, True), fill=(255, 255, 255))
        tw = d.textlength(tag, font=font(15, True)) + 26
        d.rounded_rectangle([632 - tw - 14, y + 12, 618, y + 42], 15, fill=col)
        d.text((632 - tw, y + 19), tag, font=font(15, True), fill=(255, 255, 255))
        d.rounded_rectangle([144, y + 58, 600, y + 70], 6, fill=(255, 255, 255, 40))
        d.rounded_rectangle([144, y + 58, 144 + 456 * pct, y + 70], 6, fill=ACCENT2)
    # draft + checklist (right)
    d.rounded_rectangle([684, 272, 1152, 702], 28, fill=(255, 255, 255, 14), outline=(196, 181, 253, 80), width=2)
    d.text((712, 292), "MESSAGE DRAFT — NOT SENT", font=font(17, True), fill=(196, 181, 253))
    d.rounded_rectangle([712, 326, 1124, 486], 18, fill=(13, 5, 31, 235), outline=(196, 181, 253, 80))
    drafts = [("Café Serra Alta", "Coffee beans 1 kg: 24 units"),
              ("MedSupply", "Nitrile gloves (box): 36 units"),
              ("LimpaTudo", "Detergent 5 L: 8 units"),
              ("Papelaria Central", "Toner cartridge: 1 units")]
    sup, line = drafts[sel]
    lines = [f"Hello {sup} team,", "", "Draft order (pending approval):",
             f"- {line}", "", "Please confirm price & lead time."]
    for i, ln in enumerate(lines):
        d.text((732, 342 + i * 24), ln, font=font(18), fill=(233, 228, 255))
    d.text((712, 506), "FOLLOW-UP CHECKLIST", font=font(17, True), fill=(196, 181, 253))
    done = 1 + int(t * 4)
    checks = ["Confirm current price", "Confirm lead time", "Human approval", "Schedule delivery"]
    for i, c in enumerate(checks):
        y = 534 + i * 36
        d.rounded_rectangle([712, y, 1124, y + 32], 12, fill=(255, 255, 255, 14))
        d.rounded_rectangle([726, y + 7, 744, y + 25], 4, outline=ACCENT, width=3,
                            fill=ACCENT if i < done else None)
        if i < done:
            d.line([(729, y + 16), (734, y + 21), (742, y + 10)], fill=(255, 255, 255), width=3)
        d.text((758, y + 6), c, font=font(18), fill=(243, 239, 255))
    # animated automation progress sweep
    d.rounded_rectangle([712, 682, 1124, 692], 6, fill=(255, 255, 255, 35))
    d.rounded_rectangle([712, 682, 712 + 412 * t, 692], 6, fill=ACCENT2)
    return img


def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(0.3).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(i / 11) for i in range(12)]
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=150, loop=0)
    print("assets ok")


if __name__ == "__main__":
    main()
