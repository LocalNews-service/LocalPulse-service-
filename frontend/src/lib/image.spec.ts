import { describe, expect, it } from "vitest";
import { imageSources } from "@/lib/image";

describe("imageSources", () => {
  it("returns nothing for an empty address", () => {
    expect(imageSources("")).toEqual({ src: "", srcSet: "" });
  });

  it("offers 1x and 2x for a plain picture", () => {
    expect(imageSources("https://cdn.example.com/a.jpg")).toEqual({
      src: "https://cdn.example.com/a.jpg",
      srcSet: "https://cdn.example.com/a.jpg 1x, https://cdn.example.com/a.jpg 2x",
    });
  });

  it("builds width variants for a hosted picture", () => {
    const result = imageSources("https://res.cloudinary.com/demo/upload/a.jpg");
    expect(result.src).toContain("/upload/f_auto,q_auto/");
    expect(result.srcSet).toContain("w_320");
    expect(result.srcSet).toContain("1280w");
  });
});
