import { inflateRawSync } from "node:zlib";

export const zipText = (file: Buffer) => {
  let end = file.length - 22;
  while (end >= 0 && file.readUInt32LE(end) !== 0x06054b50) end--;
  if (end < 0) throw new Error("not a zip file");
  const count = file.readUInt16LE(end + 10);
  let pos = file.readUInt32LE(end + 16);
  let text = "";
  for (let i = 0; i < count; i++) {
    const method = file.readUInt16LE(pos + 10);
    const size = file.readUInt32LE(pos + 20);
    const local = file.readUInt32LE(pos + 42);
    const start = local + 30 + file.readUInt16LE(local + 26) + file.readUInt16LE(local + 28);
    const data = file.subarray(start, start + size);
    text += (method === 8 ? inflateRawSync(data) : data).toString("utf8");
    pos +=
      46 + file.readUInt16LE(pos + 28) + file.readUInt16LE(pos + 30) + file.readUInt16LE(pos + 32);
  }
  return text;
};
