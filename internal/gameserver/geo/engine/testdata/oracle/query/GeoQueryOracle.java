import java.awt.Color;
import java.io.ByteArrayOutputStream;
import java.io.DataOutputStream;
import java.io.File;
import java.io.IOException;
import java.io.PrintWriter;
import java.lang.reflect.Field;
import java.lang.reflect.Method;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Paths;
import java.util.ArrayList;
import java.util.Collections;
import java.util.LinkedHashMap;
import java.util.LinkedHashSet;
import java.util.List;
import java.util.Map;
import java.util.Random;
import java.util.Set;
import java.util.TreeMap;

import javax.xml.parsers.DocumentBuilderFactory;

import org.w3c.dom.Element;
import org.w3c.dom.NamedNodeMap;
import org.w3c.dom.NodeList;

import net.sf.l2j.Config;
import net.sf.l2j.commons.data.StatSet;
import net.sf.l2j.gameserver.enums.GeoType;
import net.sf.l2j.gameserver.geoengine.GeoEngine;
import net.sf.l2j.gameserver.geoengine.geodata.ABlock;
import net.sf.l2j.gameserver.geoengine.geodata.IGeoObject;
import net.sf.l2j.gameserver.geoengine.pathfinding.Node;
import net.sf.l2j.gameserver.model.location.Location;
import net.sf.l2j.gameserver.model.location.Point2D;
import net.sf.l2j.gameserver.network.serverpackets.ExServerPrimitive;

/**
 * Captures reference GeoEngine answers as "query TAB answer" lines, which
 * query_oracle_test.go replays against the Go engine. Lines run in order: object, door, add and
 * remove lines build the overlay state every later query sees.
 *
 * synthetic &lt;out&gt;: a hand-made L2J region written into the working directory, every other
 * region unloaded. The golden carries the region's blocks, so it replays without geodata.
 *
 * shipped &lt;out&gt; &lt;geodata dir&gt; &lt;doors.xml&gt;: the shipped L2OFF geodata and every shipped door,
 * run from aCis_gameserver/ so its region list resolves.
 */
public final class GeoQueryOracle
{
	/** The synthetic region's tile, and the one west of it that stays unloaded. */
	private static final int REGION_X = 18;
	private static final int REGION_Y = 18;
	private static final int BASE_GX = (REGION_X - 16) * 2048;
	private static final int BASE_GY = (REGION_Y - 10) * 2048;

	private static final Map<Integer, GeoObject> OBJECTS = new TreeMap<>();
	private static final Set<Integer> ACTIVE = new LinkedHashSet<>();

	private static PrintWriter _out;
	private static GeoEngine _engine;
	private static int _lines;

	private static final class GeoObject implements IGeoObject
	{
		final int gx, gy, gz, height;
		final byte[][] data;

		GeoObject(int gx, int gy, int gz, int height, byte[][] data)
		{
			this.gx = gx;
			this.gy = gy;
			this.gz = gz;
			this.height = height;
			this.data = data;
		}

		@Override
		public int getGeoX()
		{
			return gx;
		}

		@Override
		public int getGeoY()
		{
			return gy;
		}

		@Override
		public int getGeoZ()
		{
			return gz;
		}

		@Override
		public int getHeight()
		{
			return height;
		}

		@Override
		public byte[][] getObjectGeoData()
		{
			return data;
		}

		String describe()
		{
			final StringBuilder sb = new StringBuilder();
			sb.append(gx).append(',').append(gy).append(',').append(gz).append(',').append(height).append(',');
			for (int ix = 0; ix < data.length; ix++)
			{
				if (ix > 0)
					sb.append('/');
				for (byte b : data[ix])
					sb.append(String.format("%02x", b & 0xFF));
			}
			return sb.toString();
		}
	}

	public static void main(String[] args) throws Exception
	{
		Config.MAX_GEOPATH_FAIL_COUNT = 50;
		Config.PART_OF_CHARACTER_HEIGHT = 75;
		Config.MAX_OBSTACLE_HEIGHT = 32;
		Config.MOVE_WEIGHT = 10;
		Config.MOVE_WEIGHT_DIAG = 14;
		Config.OBSTACLE_WEIGHT = 30;
		Config.OBSTACLE_WEIGHT_DIAG = (int) (Config.OBSTACLE_WEIGHT * Math.sqrt(2));
		Config.HEURISTIC_WEIGHT = 12;
		Config.MAX_ITERATIONS = 10000;

		try (PrintWriter out = new PrintWriter(args[1], StandardCharsets.UTF_8))
		{
			_out = out;
			if (args[0].equals("synthetic"))
				synthetic();
			else
				shipped(args[2], args[3]);
		}
		System.err.println(args[0] + ": " + _lines + " lines -> " + args[1]);
	}

	private static void emit(String query, String answer)
	{
		_out.print(query + "\t" + answer + "\n");
		_lines++;
	}

	// Synthetic region.

	/** One L2J cell word: height (a multiple of 8) and its NSWE flags. */
	private static int word(int height, int nswe)
	{
		return ((height << 1) & 0xFFF0) | nswe;
	}

	/** The layers of region cell cx, cy, in file order; null where the block is flat. */
	private static int[] cellLayers(int cx, int cy)
	{
		final int by = cy / 8;
		switch (by)
		{
			case 0:
			{
				// Rolling terrain with some one-sided walls.
				int nswe = 0xF;
				if (cx % 7 == 3)
					nswe &= ~0x1;
				if (cx % 7 == 4)
					nswe &= ~0x2;
				if (cy == 3 && cx % 5 == 0)
					nswe &= ~0x4;
				return new int[] { word(8 * ((cx + cy) % 4), nswe) };
			}
			case 1:
			{
				// A bridge at 0 over a floor at -200, a roof over part of it, and one cell
				// whose layers are stored top first.
				if (cx == 20 && cy == 12)
					return new int[] { word(0, 0xF), word(-200, 0xF) };
				if (cx == 21 && cy == 12)
					return new int[] { word(160, 0x0), word(-200, 0xB), word(0, 0xF) };
				if (cx >= 14 && cx <= 17)
					return new int[] { word(-200, 0xF), word(0, 0xF), word(160, 0xF) };
				if (cx >= 24)
					return new int[] { word(-200, 0xF) };
				return new int[] { word(-200, 0xF), word(0, 0xF) };
			}
			case 2:
			{
				// Pillars of growing height across the way, for sight heights.
				if (cx == 6 && cy >= 17 && cy <= 22)
					return new int[] { word(16, 0x0) };
				if (cx == 12 && cy >= 17 && cy <= 22)
					return new int[] { word(40, 0x0) };
				if (cx == 18 && cy >= 17 && cy <= 22)
					return new int[] { word(64, 0x0) };
				if (cx == 24 && cy >= 17 && cy <= 22)
					return new int[] { word(96, 0x0) };
				return new int[] { word(0, 0xF) };
			}
			default:
				return null;
		}
	}

	/** Writes the region as an L2J file and echoes every block that is not the default. */
	private static void writeRegion(File file) throws IOException
	{
		emit("region " + REGION_X + " " + REGION_Y, "default=flat:0000");
		final ByteArrayOutputStream bytes = new ByteArrayOutputStream();
		final DataOutputStream out = new DataOutputStream(bytes);
		for (int bx = 0; bx < 256; bx++)
		{
			for (int by = 0; by < 256; by++)
			{
				if (bx >= 4 || by >= 4)
				{
					out.writeByte(0);
					writeShort(out, 0);
					continue;
				}
				final StringBuilder sb = new StringBuilder();
				if (by == 3)
				{
					final int height = bx % 2 == 0 ? -64 : 24;
					out.writeByte(0);
					writeShort(out, height);
					sb.append("flat:").append(hex(height));
				}
				else
				{
					final boolean multi = by == 1;
					out.writeByte(multi ? 2 : 1);
					sb.append(multi ? "multi:" : "complex:");
					for (int x = 0; x < 8; x++)
					{
						for (int y = 0; y < 8; y++)
						{
							final int[] layers = cellLayers(bx * 8 + x, by * 8 + y);
							if (x + y > 0)
								sb.append(',');
							if (multi)
								out.writeByte(layers.length);
							for (int i = 0; i < layers.length; i++)
							{
								writeShort(out, layers[i]);
								if (i > 0)
									sb.append('.');
								sb.append(hex(layers[i]));
							}
						}
					}
				}
				emit("block " + bx + " " + by, sb.toString());
			}
		}
		Files.write(file.toPath(), bytes.toByteArray());
	}

	private static void writeShort(DataOutputStream out, int value) throws IOException
	{
		out.writeByte(value & 0xFF);
		out.writeByte((value >> 8) & 0xFF);
	}

	private static String hex(int value)
	{
		return String.format("%04x", value & 0xFFFF);
	}

	private static void synthetic() throws Exception
	{
		new File("config").mkdir();
		new File("geodata").mkdir();
		Files.writeString(Paths.get("config/geoengine.properties"), REGION_X + "_" + REGION_Y + " = true\n");
		Config.GEODATA_PATH = "geodata/";
		Config.GEODATA_TYPE = GeoType.L2J;
		writeRegion(new File("geodata/" + String.format(GeoType.L2J.getFilename(), REGION_X, REGION_Y)));
		_engine = GeoEngine.getInstance();

		// The decoded cells, every layer of the bridge row and a sample of the others.
		for (int cx = 0; cx < 32; cx++)
			for (int cy : new int[] { 0, 3, 7, 9, 12, 17, 20, 23, 27 })
				for (int z : new int[] { -300, -200, -96, 0, 80, 200 })
					if (cy == 12 || cy == 9 || z == 0)
						cell(BASE_GX + cx, BASE_GY + cy, z, 0);

		// Crossing into and out of the unloaded region west of the synthetic one.
		for (int[] c : new int[][] { { 3, 12, 0 }, { 3, 12, -200 }, { 3, 2, 0 }, { 3, 20, 0 }, { 3, 27, -64 }, { 3, 100, 0 }, { 3, 100, -3000 } })
		{
			for (int[] d : new int[][] { { -6, c[1], c[2] }, { -6, c[1], -500 }, { -1, c[1] + 2, 400 } })
			{
				final int[] in = at(c[0], c[1], c[2]);
				final int[] outside = at(d[0], d[1], d[2]);
				queries(in, outside, 34.5, 0);
				queries(outside, in, 34.5, 0);
				height(outside);
			}
		}
		cell(BASE_GX - 1, BASE_GY + 12, 123, 0);
		cell(BASE_GX - 1, BASE_GY + 12, -4321, 0);

		// Sight over pillars at several eye heights.
		for (int[] pair : new int[][] { { 2, 9 }, { 9, 15 }, { 15, 21 }, { 21, 28 }, { 2, 28 } })
			for (double[] h : new double[][] { { 0, 0 }, { 12, 12 }, { 17.25, 17.25 }, { 34.5, 34.5 }, { 60.75, 12 }, { 12, 60.75 }, { 96, 96 } })
				see(at(pair[0], 19, 0), h[0], at(pair[1], 20, 0), h[1], 0);

		// Overlay objects: 1 and 2 stack on the bridge deck, 3 sits on the floor under them,
		// 4 spans two blocks of the pillar row.
		object(1, 6, 10, 0, 64, rectangle(5, 5));
		object(2, 8, 11, 0, 32, rectangle(5, 4));
		object(3, 7, 10, -200, 48, rectangle(5, 5));
		object(4, 3, 17, 0, 128, diamond(9));
		overlayState();
		for (int id = 1; id <= 4; id++)
		{
			add(id);
			overlayState();
		}
		traces();
		for (int id : new int[] { 1, 3, 2, 4 })
		{
			remove(id);
			overlayState();
		}
		iterationCutoff();
	}

	/**
	 * Routes around ever longer walls on open ground, until the search gives up at its
	 * iteration limit.
	 */
	private static void iterationCutoff()
	{
		int id = 10;
		for (int half : new int[] { 10, 30, 40, 50, 55, 60, 65, 70, 80, 120 })
		{
			object(id, 199, 200 - half, 0, 128, rectangle(3, 2 * half + 3));
			add(id);
			final int[] a = at(190, 201, 0);
			final int[] b = at(210, 201, 0);
			emit("cutoff " + point(a) + " " + point(b), route(a, b));
			remove(id);
			id++;
		}
	}

	private static boolean[][] rectangle(int w, int h)
	{
		final boolean[][] in = new boolean[w][h];
		for (int x = 1; x < w - 1; x++)
			for (int y = 1; y < h - 1; y++)
				in[x][y] = true;
		return in;
	}

	private static boolean[][] diamond(int size)
	{
		final boolean[][] in = new boolean[size][6];
		for (int x = 1; x < size - 1; x++)
			for (int y = 1; y < 5; y++)
				in[x][y] = Math.abs(x - size / 2) + Math.abs(y - 2) <= 3;
		return in;
	}

	private static void object(int id, int cx, int cy, int gz, int height, boolean[][] inside)
	{
		final GeoObject o = new GeoObject(BASE_GX + cx, BASE_GY + cy, gz, height, GeoEngine.calculateGeoObject(inside));
		OBJECTS.put(id, o);
		final StringBuilder mask = new StringBuilder();
		for (int x = 0; x < inside.length; x++)
		{
			if (x > 0)
				mask.append('/');
			for (boolean b : inside[x])
				mask.append(b ? '1' : '0');
		}
		emit("object " + id + " " + o.gx + " " + o.gy + " " + gz + " " + height + " " + mask, o.describe());
	}

	/** Every query against the current overlay: cells, then walks across it on both floors. */
	private static void overlayState()
	{
		for (int[] c : new int[][] { { 6, 11 }, { 7, 11 }, { 8, 11 }, { 9, 12 }, { 10, 12 }, { 11, 13 }, { 8, 13 }, { 12, 12 }, { 5, 11 }, { 6, 19 }, { 7, 19 }, { 9, 18 }, { 4, 20 } })
		{
			for (int z : new int[] { -200, -152, 0, 40, 100 })
			{
				cell(BASE_GX + c[0], BASE_GY + c[1], z, 0);
				for (int id : ACTIVE)
					cell(BASE_GX + c[0], BASE_GY + c[1], z, id);
			}
		}
		for (int[] w : new int[][] { { 3, 12, 15, 12, 0 }, { 3, 12, 15, 12, -200 }, { 9, 8, 9, 15, 0 }, { 9, 8, 9, 15, -200 }, { 4, 9, 14, 14, 0 }, { 14, 10, 4, 13, -200 }, { 8, 12, 15, 12, 0 }, { 1, 19, 15, 19, 0 }, { 7, 16, 7, 23, 0 }, { 5, 11, 13, 11, 64 } })
		{
			final int[] a = at(w[0], w[1], w[4]);
			final int[] b = at(w[2], w[3], w[4]);
			queries(a, b, 34.5, 0);
			queries(b, a, 34.5, 0);
			for (int id : ACTIVE)
				see(a, 34.5, b, 34.5, id);
		}
	}

	private static void traces()
	{
		for (int[] w : new int[][] { { 3, 12, 9, 12, 0 }, { 3, 12, 9, 12, -200 }, { 9, 8, 10, 15, 0 }, { 1, 1, 7, 4, 0 }, { 2, 19, 9, 20, 0 }, { 14, 10, 19, 14, -200 }, { 3, 25, 6, 29, -64 }, { 2, 12, -3, 11, 0 }, { 8, 12, 8, 12, 0 } })
		{
			final int[] a = at(w[0], w[1], w[4]);
			final int[] b = at(w[2], w[3], w[4]);
			trace("move", a, 0, b, 0);
			trace("valid", a, 0, b, 0);
			trace("see", a, 34.5, b, 34.5);
			trace("see", b, 12, a, 60.75);
			trace("fly", a, 46, b, 0);
			trace("fly", new int[] { a[0], a[1], a[2] + 120 }, 46, new int[] { b[0], b[1], b[2] + 40 }, 0);
		}
	}

	/** World coordinates of the centre of region cell cx, cy. */
	private static int[] at(int cx, int cy, int z)
	{
		return new int[] { GeoEngine.getWorldX(BASE_GX + cx), GeoEngine.getWorldY(BASE_GY + cy), z };
	}

	// Shipped geodata.

	private static void shipped(String geodata, String doorsFile) throws Exception
	{
		Config.GEODATA_PATH = geodata;
		Config.GEODATA_TYPE = GeoType.L2OFF;
		_engine = GeoEngine.getInstance();

		// Every shipped door, shaped by the reference loader's own code.
		final Map<Integer, int[]> positions = new TreeMap<>();
		final NodeList doors = DocumentBuilderFactory.newInstance().newDocumentBuilder().parse(new File(doorsFile)).getElementsByTagName("door");
		for (int i = 0; i < doors.getLength(); i++)
		{
			final Element door = (Element) doors.item(i);
			final StatSet set = new StatSet();
			attributes(set, door);
			for (String tag : new String[] { "stats", "function" })
			{
				final NodeList nodes = door.getElementsByTagName(tag);
				for (int j = 0; j < nodes.getLength(); j++)
					attributes(set, (Element) nodes.item(j));
			}
			final Element position = (Element) door.getElementsByTagName("position").item(0);
			final int[] pos = new int[] { number(position, "x"), number(position, "y"), number(position, "z") };
			set.set("posX", pos[0]);
			set.set("posY", pos[1]);
			set.set("posZ", pos[2]);
			final List<Point2D> coords = new ArrayList<>();
			int minX = Integer.MAX_VALUE, maxX = Integer.MIN_VALUE, minY = Integer.MAX_VALUE, maxY = Integer.MIN_VALUE;
			final NodeList locs = door.getElementsByTagName("loc");
			for (int j = 0; j < locs.getLength(); j++)
			{
				final int x = number((Element) locs.item(j), "x");
				final int y = number((Element) locs.item(j), "y");
				coords.add(new Point2D(x, y));
				minX = Math.min(minX, x);
				maxX = Math.max(maxX, x);
				minY = Math.min(minY, y);
				maxY = Math.max(maxY, y);
			}
			DoorShape.shape(set, coords, minX, maxX, minY, maxY);
			final int id = set.getInteger("id");
			if (!set.containsKey("geoData"))
			{
				emit("door " + id, "skipped");
				continue;
			}
			// DoorTemplate reads "height", as clamped above, as its collision height, which
			// Door.getHeight() truncates.
			final GeoObject o = new GeoObject(set.getInteger("geoX"), set.getInteger("geoY"), set.getInteger("geoZ"), (int) set.getDouble("height"), set.getObject("geoData", byte[][].class));
			OBJECTS.put(id, o);
			positions.put(id, pos);
			emit("door " + id, o.describe());
		}

		// The doors queried closed: the Gludio castle station door, the first door standing
		// over a lower layer, and the first two doors sharing a block.
		final Set<Integer> chosen = new LinkedHashSet<>();
		chosen.add(19210008);
		for (int id : OBJECTS.keySet())
		{
			if (!chosen.contains(id) && lowerCell(OBJECTS.get(id)) != null)
			{
				chosen.add(id);
				break;
			}
		}
		pair:
		for (int a : OBJECTS.keySet())
		{
			for (int b : OBJECTS.keySet())
			{
				if (a < b && !chosen.contains(a) && !chosen.contains(b) && overlap(OBJECTS.get(a), OBJECTS.get(b)))
				{
					chosen.add(a);
					chosen.add(b);
					break pair;
				}
			}
		}
		for (int id : chosen)
			doorState(id, positions.get(id), "open");
		for (int id : chosen)
			add(id);
		for (int id : chosen)
			doorState(id, positions.get(id), "closed");
		for (int id : chosen)
			remove(id);

		eyeHeights(positions.get(19210008));
	}

	private static void attributes(StatSet set, Element element)
	{
		final NamedNodeMap attrs = element.getAttributes();
		for (int i = 0; i < attrs.getLength(); i++)
			set.set(attrs.item(i).getNodeName(), attrs.item(i).getNodeValue());
	}

	private static int number(Element element, String name)
	{
		return Integer.parseInt(element.getAttribute(name));
	}

	/** A covered cell of o with a layer well below the door's floor, as {gx, gy, height}. */
	private static int[] lowerCell(GeoObject o)
	{
		for (int ix = 0; ix < o.data.length; ix++)
		{
			for (int iy = 0; iy < o.data[ix].length; iy++)
			{
				if (o.data[ix][iy] == (byte) 0xFF)
					continue;
				final ABlock block = _engine.getBlock(o.gx + ix, o.gy + iy);
				final int i = block.getIndexBelow(o.gx + ix, o.gy + iy, o.gz - 48, null);
				if (i >= 0 && block.hasGeoPos())
				{
					final int h = block.getHeight(i, null);
					if (h < o.gz - 48)
						return new int[] { o.gx + ix, o.gy + iy, h };
				}
			}
		}
		return null;
	}

	/** Whether two doors change the same cell. */
	private static boolean overlap(GeoObject a, GeoObject b)
	{
		for (int ix = 0; ix < a.data.length; ix++)
		{
			for (int iy = 0; iy < a.data[ix].length; iy++)
			{
				final int bx = a.gx + ix - b.gx;
				final int by = a.gy + iy - b.gy;
				if (a.data[ix][iy] != (byte) 0xFF && bx >= 0 && by >= 0 && bx < b.data.length && by < b.data[bx].length && b.data[bx][by] != (byte) 0xFF)
					return true;
			}
		}
		return false;
	}

	/** Cells under door id and walks, sights and routes through it. */
	private static void doorState(int id, int[] pos, String state)
	{
		emit("# door " + id + " " + state, "-");
		final GeoObject o = OBJECTS.get(id);
		final List<int[]> covered = new ArrayList<>();
		for (int ix = 0; ix < o.data.length; ix++)
			for (int iy = 0; iy < o.data[ix].length; iy++)
				if (o.data[ix][iy] != (byte) 0xFF)
					covered.add(new int[] { o.gx + ix, o.gy + iy });
		final int[] lower = lowerCell(o);
		final int step = Math.max(1, covered.size() / 12);
		for (int i = 0; i < covered.size(); i += step)
		{
			for (int z : new int[] { o.gz, o.gz + o.height + 16, o.gz - 64, o.gz - 512 })
			{
				cell(covered.get(i)[0], covered.get(i)[1], z, 0);
				if (ACTIVE.contains(id))
					cell(covered.get(i)[0], covered.get(i)[1], z, id);
			}
		}
		if (lower != null)
		{
			cell(lower[0], lower[1], lower[2], 0);
			cell(lower[0], lower[1], lower[2] + 16, 0);
		}

		// Cross the footprint along its thin axis.
		final boolean alongX = o.data.length <= o.data[0].length;
		final List<Integer> floors = new ArrayList<>();
		floors.add(pos[2]);
		if (lower != null)
			floors.add(lower[2]);
		for (int floor : floors)
		{
			for (int distance : new int[] { 48, 128, 300 })
			{
				for (int side : new int[] { -32, 0, 40 })
				{
					final int[] a = new int[] { pos[0] + (alongX ? -distance : side), pos[1] + (alongX ? side : -distance), floor };
					final int[] b = new int[] { pos[0] + (alongX ? distance : side), pos[1] + (alongX ? side : distance), floor };
					a[2] = _engine.getHeight(a[0], a[1], floor);
					b[2] = _engine.getHeight(b[0], b[1], floor);
					queries(a, b, 34.5, 0);
					queries(b, a, 34.5, 0);
					if (ACTIVE.contains(id))
					{
						see(a, 34.5, b, 34.5, id);
						see(b, 34.5, a, 34.5, id);
					}
				}
			}
		}
		// The Gludio station start point, just short of its door.
		if (id == 19210008)
		{
			final int[] start = new int[] { -19032, 108072, -2032 };
			for (int[] to : new int[][] { { -18950, 108072, -2032 }, { -18960, 108130, -2032 }, { -19032, 108200, -2032 } })
				queries(start, to, 34.5, 0);
		}
	}

	/** Sight between random nearby points, at eye heights and at none, keeping those that differ. */
	private static void eyeHeights(int[] station)
	{
		emit("# eye heights", "-");
		final int[][] centres = { station, { 83400, 147943, -3404 }, { -14380, 123500, -3100 }, { 147450, -55300, -2730 }, { 146450, 27300, -2200 }, { 46934, 51467, -2977 } };
		// Collision heights of player and monster bodies; eye height is height * 2 * 75%.
		final double[] bodies = { 8, 11.5, 22.85, 23, 24.5, 40.5, 80 };
		final Random random = new Random(1);
		int differing = 0;
		int same = 0;
		for (int i = 0; i < 400000 && (differing < 120 || same < 60); i++)
		{
			final int[] centre = centres[i % centres.length];
			final int[] a = new int[] { centre[0] + random.nextInt(1201) - 600, centre[1] + random.nextInt(1201) - 600, centre[2] };
			final int[] b = new int[] { a[0] + random.nextInt(601) - 300, a[1] + random.nextInt(601) - 300, centre[2] };
			a[2] = _engine.getHeight(a[0], a[1], centre[2]);
			b[2] = _engine.getHeight(b[0], b[1], a[2]);
			final double ah = bodies[random.nextInt(bodies.length)] * 2 * Config.PART_OF_CHARACTER_HEIGHT / 100;
			final double bh = bodies[random.nextInt(bodies.length)] * 2 * Config.PART_OF_CHARACTER_HEIGHT / 100;
			final boolean eyes = _engine.canSee(a[0], a[1], a[2], ah, b[0], b[1], b[2], bh, null, null) && _engine.canSee(b[0], b[1], b[2], bh, a[0], a[1], a[2], ah, null, null);
			final boolean feet = _engine.canSee(a[0], a[1], a[2], 0, b[0], b[1], b[2], 0, null, null) && _engine.canSee(b[0], b[1], b[2], 0, a[0], a[1], a[2], 0, null, null);
			if (eyes != feet ? differing < 120 : same < 60)
			{
				if (eyes != feet)
					differing++;
				else
					same++;
				see(a, ah, b, bh, 0);
				see(a, 0, b, 0, 0);
			}
		}
		System.err.println("eye heights: " + differing + " pairs differ from zero heights, " + same + " do not");
	}

	// Queries.

	private static String point(int[] p)
	{
		return p[0] + " " + p[1] + " " + p[2];
	}

	private static void add(int id)
	{
		_engine.addGeoObject(OBJECTS.get(id));
		ACTIVE.add(id);
		emit("add " + id, "-");
	}

	private static void remove(int id)
	{
		_engine.removeGeoObject(OBJECTS.get(id));
		ACTIVE.remove(id);
		emit("remove " + id, "-");
	}

	private static void queries(int[] a, int[] b, double eye, int ignore)
	{
		emit("move " + point(a) + " " + point(b), Boolean.toString(_engine.canMoveToTarget(a[0], a[1], a[2], b[0], b[1], b[2])));
		emit("valid " + point(a) + " " + point(b), location(_engine.getValidLocation(a[0], a[1], a[2], b[0], b[1], b[2], null)));
		see(a, eye, b, eye, ignore);
		path(a, b);
	}

	private static void height(int[] p)
	{
		emit("height " + point(p), Integer.toString(_engine.getHeight(p[0], p[1], p[2])));
	}

	private static void see(int[] a, double ah, int[] b, double bh, int ignore)
	{
		final IGeoObject o = ignore == 0 ? null : OBJECTS.get(ignore);
		final boolean forth = _engine.canSee(a[0], a[1], a[2], ah, b[0], b[1], b[2], bh, o, null);
		final boolean back = _engine.canSee(b[0], b[1], b[2], bh, a[0], a[1], a[2], ah, o, null);
		emit("see " + point(a) + " " + ah + " " + point(b) + " " + bh + " " + ignore, forth + "," + back);
	}

	private static void path(int[] a, int[] b)
	{
		emit("path " + point(a) + " " + point(b), route(a, b));
	}

	private static String route(int[] a, int[] b)
	{
		final List<Location> path = _engine.findPath(a[0], a[1], a[2], b[0], b[1], b[2], false, null);
		final StringBuilder sb = new StringBuilder();
		if (path.isEmpty())
			sb.append("none");
		else
		{
			sb.append(((Node) path.get(path.size() - 1)).getCostG());
			for (Location p : path)
				sb.append(';').append(location(p));
		}
		return sb.toString();
	}

	private static String location(Location p)
	{
		return p.getX() + "," + p.getY() + "," + p.getZ();
	}

	private static void cell(int gx, int gy, int z, int ignore)
	{
		final IGeoObject o = ignore == 0 ? null : OBJECTS.get(ignore);
		final ABlock block = _engine.getBlock(gx, gy);
		final int below = block.getIndexBelow(gx, gy, z, o);
		final int above = block.getIndexAbove(gx, gy, z, o);
		emit("cell " + gx + " " + gy + " " + z + " " + ignore, "near=" + _engine.getHeightNearest(gx, gy, z, o) + "/" + _engine.getNsweNearest(gx, gy, z, o)
			+ " below=" + (below < 0 ? "none" : block.getHeight(below, o) + "/" + block.getNswe(below, o))
			+ " above=" + (above < 0 ? "none" : block.getHeight(above, o) + "/" + block.getNswe(above, o)));
	}

	/** Runs one query with a debug drawing and records its result and every stroke. */
	private static void trace(String kind, int[] a, double ah, int[] b, double bh)
	{
		try
		{
			// The container packet never splits; ordered sets keep the order strokes are added in.
			final ExServerPrimitive debug = new ExServerPrimitive();
			for (String name : new String[] { "_points", "_lines" })
			{
				final Field f = ExServerPrimitive.class.getDeclaredField(name);
				f.setAccessible(true);
				f.set(debug, Collections.synchronizedSet(new LinkedHashSet<>()));
			}
			final String result = switch (kind)
			{
				case "move" -> Boolean.toString(_engine.canMove(a[0], a[1], a[2], b[0], b[1], b[2], debug));
				case "valid" -> location(_engine.getValidLocation(a[0], a[1], a[2], b[0], b[1], b[2], debug));
				case "see" -> Boolean.toString(_engine.canSee(a[0], a[1], a[2], ah, b[0], b[1], b[2], bh, null, debug));
				case "fly" -> location(_engine.getValidFlyLocation(a[0], a[1], a[2], ah, b[0], b[1], b[2], debug));
				default -> throw new IllegalArgumentException(kind);
			};
			emit("trace " + kind + " " + point(a) + " " + ah + " " + point(b) + " " + bh, result + "|" + strokes(debug, "_points") + "|" + strokes(debug, "_lines"));
		}
		catch (ReflectiveOperationException e)
		{
			throw new IllegalStateException(e);
		}
	}

	/** The points or lines of a drawing, as label,rrggbb,colored,x,y,z[,x2,y2,z2] joined by ';'. */
	private static String strokes(ExServerPrimitive debug, String set) throws ReflectiveOperationException
	{
		final Field f = ExServerPrimitive.class.getDeclaredField(set);
		f.setAccessible(true);
		final StringBuilder sb = new StringBuilder();
		for (Object stroke : (Set<?>) f.get(debug))
		{
			if (sb.length() > 0)
				sb.append(';');
			sb.append(call(stroke, "getName")).append(',').append(String.format("%06x", ((Integer) call(stroke, "getColor")) & 0xFFFFFF)).append(',').append(((Boolean) call(stroke, "isNameColored")) ? 1 : 0);
			sb.append(',').append(call(stroke, "getX")).append(',').append(call(stroke, "getY")).append(',').append(call(stroke, "getZ"));
			if (set.equals("_lines"))
				sb.append(',').append(call(stroke, "getX2")).append(',').append(call(stroke, "getY2")).append(',').append(call(stroke, "getZ2"));
		}
		return sb.toString();
	}

	private static Object call(Object target, String name) throws ReflectiveOperationException
	{
		for (Class<?> c = target.getClass(); c != null; c = c.getSuperclass())
		{
			try
			{
				final Method m = c.getDeclaredMethod(name);
				m.setAccessible(true);
				return m.invoke(target);
			}
			catch (NoSuchMethodException e)
			{
				// Declared on a superclass.
			}
		}
		throw new NoSuchMethodException(name);
	}
}
