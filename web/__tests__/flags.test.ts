import { streamUrl } from "../lib/flags";

describe("streamUrl", () => {
  it("points at the SSE endpoint", () => {
    expect(streamUrl()).toContain("/flags/stream");
  });
});
