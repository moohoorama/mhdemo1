
// Append to the approved dots.js or village.js renderer. Store each distinct 16x16 tile once.
const xuzhou = process.argv[3] === 'xuzhou'
const tile = 16, columns = xuzhou ? 256 : 128
const tiles = new Map()
const frames = Buffer.alloc(N * W * H / (tile * tile) * 2)
let cursor = 0
const patch = Buffer.alloc(tile * tile * 3)
for (let frame = 0; frame < N; frame++) {
  render(frame)
  for (let y = 0; y < H; y += tile) {
    for (let x = 0; x < W; x += tile) {
      for (let j = 0; j < tile; j++) {
        const start = ((y + j) * W + x) * 3
        buf.copy(patch, j * tile * 3, start, start + tile * 3)
      }
      const key = patch.toString('latin1')
      if (!tiles.has(key)) tiles.set(key, tiles.size)
      frames.writeUInt16LE(tiles.get(key), cursor)
      cursor += 2
    }
  }
}
render(N)
if (!(xuzhou ? first : initial).equals(buf)) throw Error('loop seam')
const width = columns * tile, height = Math.ceil(tiles.size / columns) * tile
const atlas = Buffer.alloc(width * height * 3)
for (const [key, id] of tiles) {
  const pixels = Buffer.from(key, 'latin1')
  for (let j = 0; j < tile; j++) {
    const offset = (Math.floor(id / columns) * tile + j) * width + id % columns * tile
    pixels.copy(atlas, offset * 3, j * tile * 3, (j + 1) * tile * 3)
  }
}
const path = process.argv[2] + (xuzhou ? '/xuzhou' : '/coalition')
exec('magick', ['-size', width+'x'+height, '-depth','8','rgb:-','-strip',path+'.png'], {input:atlas})
fs.writeFileSync(path+'.idx', require('zlib').deflateSync(frames,{level:9}))
console.log(tiles.size, 'unique tiles', width, height)
