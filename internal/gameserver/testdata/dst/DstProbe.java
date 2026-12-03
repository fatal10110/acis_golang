import java.time.LocalDateTime;
import java.time.ZoneId;
import java.util.Calendar;
import java.util.Locale;
import java.util.TimeZone;

/**
 * Replays the calendar schedules that run on the server's wall clock
 * (lottery drawing, fishing championship end, castle manor mode change,
 * Seven Signs period change, next siege date, hall siege date, castle siege
 * hour, festival score date) in zones with daylight saving, with the calendar
 * code the reference runs. Each line: kind zone local-input => input-epoch-ms
 * output-epoch-ms.
 */
public class DstProbe
{
	static final String[] ZONES =
	{
		"Europe/Paris",
		"America/New_York",
		"Australia/Sydney"
	};
	
	// Local wall-clock inputs, none of them in a gap or an overlap.
	static final String[] INPUTS =
	{
		"2026-03-07T10:00:00.123",
		"2026-03-08T12:00:00.250",
		"2026-03-24T19:00:00.000",
		"2026-03-26T12:00:00.500",
		"2026-03-28T10:00:00.123",
		"2026-03-28T19:00:00.000",
		"2026-03-29T12:00:00.250",
		"2026-03-31T19:00:00.000",
		"2026-04-04T10:00:00.123",
		"2026-04-05T12:00:00.000",
		"2026-10-03T10:00:00.123",
		"2026-10-04T12:00:00.000",
		"2026-10-20T19:00:00.000",
		"2026-10-24T10:00:00.123",
		"2026-10-25T12:00:00.250",
		"2026-10-27T19:00:00.000",
		"2026-10-31T10:00:00.123",
		"2026-11-01T12:00:00.000"
	};
	
	// Week edges for the week-based schedules: Sundays and Mondays (a Monday
	// plus six days is a Sunday) around the clock changes, the turn of the year
	// and a month boundary.
	static final String[] WEEK_EDGES =
	{
		"2026-02-28T19:00:00.000",
		"2026-03-01T12:00:00.250",
		"2026-03-02T12:00:00.250",
		"2026-03-23T12:00:00.250",
		"2026-03-30T12:00:00.000",
		"2026-10-18T12:00:00.250",
		"2026-10-19T12:00:00.250",
		"2026-10-26T12:00:00.000",
		"2026-12-26T19:00:00.000",
		"2026-12-27T12:00:00.250",
		"2026-12-28T12:00:00.250",
		"2027-01-03T12:00:00.000",
		"2027-01-04T12:00:00.000"
	};
	
	// Mondays one week either side of each clock change, probed before, at and
	// after the 18:00 period change.
	static final String[] MONDAYS =
	{
		"2026-03-02",
		"2026-03-09",
		"2026-03-23",
		"2026-03-30",
		"2026-04-06",
		"2026-09-28",
		"2026-10-05",
		"2026-10-19",
		"2026-10-26",
		"2026-11-02"
	};
	
	static final String[] MONDAY_TIMES =
	{
		"T10:00:00.000",
		"T17:59:59.500",
		"T18:00:00.000",
		"T18:00:30.000",
		"T20:00:00.000"
	};
	
	// approve hour, approve min, refresh hour, refresh min, maintenance min
	static final int[][] MANOR =
	{
		{6, 0, 20, 0, 6},
		{2, 30, 2, 30, 6},
		{3, 0, 1, 55, 10}
	};
	
	static long epoch(String zone, String local)
	{
		return LocalDateTime.parse(local).atZone(ZoneId.of(zone)).toInstant().toEpochMilli();
	}
	
	// The week-based schedules depend on the calendar's first day of the week;
	// the server runs Monday-first (ISO) weeks, so the probe pins Monday as the
	// first day and four minimal days in the first week (#5345).
	static Calendar at(String zone, long millis)
	{
		final Calendar cal = Calendar.getInstance(TimeZone.getTimeZone(zone), Locale.US);
		cal.setFirstDayOfWeek(Calendar.MONDAY);
		cal.setMinimalDaysInFirstWeek(4);
		cal.setTimeInMillis(millis);
		return cal;
	}
	
	static long lottery(String zone, long from)
	{
		final Calendar finishTime = at(zone, from);
		finishTime.set(Calendar.MINUTE, 0);
		finishTime.set(Calendar.SECOND, 0);
		if (finishTime.get(Calendar.DAY_OF_WEEK) == Calendar.SATURDAY)
		{
			finishTime.set(Calendar.HOUR_OF_DAY, 19);
			return finishTime.getTimeInMillis() + 604800000;
		}
		finishTime.set(Calendar.DAY_OF_WEEK, Calendar.SATURDAY);
		finishTime.set(Calendar.HOUR_OF_DAY, 19);
		return finishTime.getTimeInMillis();
	}
	
	static long fishing(String zone, long from)
	{
		final Calendar cal = at(zone, from);
		cal.set(Calendar.MINUTE, 0);
		cal.set(Calendar.SECOND, 0);
		cal.add(Calendar.DAY_OF_MONTH, 6);
		cal.set(Calendar.DAY_OF_WEEK, 3);
		cal.set(Calendar.HOUR_OF_DAY, 19);
		return cal.getTimeInMillis();
	}
	
	// The next siege date from a date already passed: the castle's siege day
	// (Sunday for castles 3, 4, 6 and 7, Saturday for the others) of the week,
	// two weeks on, at 18:00.
	static long siege(String zone, long from, int castle)
	{
		final Calendar siegeDate = at(zone, from);
		switch (castle)
		{
			case 3, 4, 6, 7:
				siegeDate.set(Calendar.DAY_OF_WEEK, Calendar.SUNDAY);
				break;
			
			default:
				siegeDate.set(Calendar.DAY_OF_WEEK, Calendar.SATURDAY);
				break;
		}
		siegeDate.add(Calendar.WEEK_OF_YEAR, 2);
		siegeDate.set(Calendar.HOUR_OF_DAY, 18);
		siegeDate.set(Calendar.MINUTE, 0);
		siegeDate.set(Calendar.SECOND, 0);
		siegeDate.set(Calendar.MILLISECOND, 0);
		return siegeDate.getTimeInMillis();
	}
	
	// Mirrors the calendar arithmetic of the period change for the two major
	// periods; the minor ones add a fixed length and have no calendar step.
	static long sevenSigns(String zone, long now)
	{
		final Calendar next = at(zone, now);
		int numDays = next.get(Calendar.DAY_OF_WEEK) - Calendar.MONDAY;
		int daysToChange = numDays < 0 ? 0 - numDays : 7 - numDays;
		if (daysToChange == 7 && (next.get(Calendar.HOUR_OF_DAY) < 18 || (next.get(Calendar.HOUR_OF_DAY) == 18 && next.get(Calendar.MINUTE) < 0)))
			daysToChange = 0;
		if (daysToChange > 0)
			next.add(Calendar.DATE, daysToChange);
		next.set(Calendar.HOUR_OF_DAY, 18);
		next.set(Calendar.MINUTE, 0);
		next.set(Calendar.SECOND, 0);
		next.set(Calendar.MILLISECOND, 0);
		return next.getTimeInMillis();
	}
	
	static long manor(String zone, long now, String mode, int[] c)
	{
		final Calendar next = at(zone, now);
		next.set(Calendar.SECOND, 0);
		switch (mode)
		{
			case "modifiable":
				next.set(Calendar.HOUR_OF_DAY, c[0]);
				next.set(Calendar.MINUTE, c[1]);
				if (next.getTimeInMillis() < now)
					next.add(Calendar.DATE, 1);
				break;
			case "maintenance":
				next.set(Calendar.HOUR_OF_DAY, c[2]);
				next.set(Calendar.MINUTE, c[3] + c[4]);
				break;
			default:
				next.set(Calendar.HOUR_OF_DAY, c[2]);
				next.set(Calendar.MINUTE, c[3]);
				break;
		}
		return next.getTimeInMillis();
	}
	
	static java.util.List<String> sevenSignsInputs()
	{
		final java.util.List<String> all = new java.util.ArrayList<>(java.util.Arrays.asList(INPUTS));
		for (String monday : MONDAYS)
			for (String time : MONDAY_TIMES)
				all.add(monday + time);
		return all;
	}
	
	// The residence dates that run on the server's default calendar: the hall
	// siege date, the castle siege hour and the festival score date. Their
	// zones add one whose clock changes at midnight, so a date step lands in
	// the skipped or repeated hour.
	static final String[] RESIDENCE_ZONES =
	{
		"Europe/Paris",
		"America/New_York",
		"Australia/Sydney",
		"America/Santiago"
	};
	
	// The days before and of each clock change of the residence zones.
	static final String[] CHANGE_DAYS =
	{
		"2026-03-07",
		"2026-03-08",
		"2026-03-28",
		"2026-03-29",
		"2026-04-03",
		"2026-04-04",
		"2026-04-05",
		"2026-09-05",
		"2026-09-06",
		"2026-10-03",
		"2026-10-04",
		"2026-10-24",
		"2026-10-25",
		"2026-10-31",
		"2026-11-01"
	};
	
	// days, months, years, hour, minute
	static final int[][] HALL =
	{
		{14, 0, 0, 12, 0},
		{0, 0, 0, 2, 30},
		{1, 0, 0, 2, 30},
		{0, 0, 0, 1, 30},
		{1, 0, 0, 1, 30},
		{1, 0, 0, 0, 30},
		{1, 0, 0, 23, 30},
		{1, 0, 0, 12, 0},
		{0, 1, 0, 12, 0},
		{0, 0, 1, 20, 0}
	};
	
	static final int[] SIEGE_HOURS = { -1, 0, 12, 13, 18, 23, 24, 25, 26, 27, 35 };
	
	// The hall's next siege date: now, schedule's days, months and years on,
	// at its hour and minute, second 0.
	static long hall(String zone, long now, int[] c)
	{
		final Calendar cal = Calendar.getInstance(TimeZone.getTimeZone(zone));
		cal.setTimeInMillis(now);
		cal.add(Calendar.DAY_OF_YEAR, c[0]);
		cal.add(Calendar.MONTH, c[1]);
		cal.add(Calendar.YEAR, c[2]);
		cal.set(Calendar.HOUR_OF_DAY, c[3]);
		cal.set(Calendar.MINUTE, c[4]);
		cal.set(Calendar.SECOND, 0);
		return cal.getTimeInMillis();
	}
	
	// The castle siege hour set on a stored siege date.
	static long castleHour(String zone, long date, int hour)
	{
		final Calendar cal = Calendar.getInstance(TimeZone.getTimeZone(zone));
		cal.setTimeInMillis(date);
		cal.set(Calendar.HOUR_OF_DAY, hour);
		return cal.getTimeInMillis();
	}
	
	// A festival score's date as the guide writes it.
	static String festival(String zone, long millis)
	{
		final Calendar cal = Calendar.getInstance(TimeZone.getTimeZone(zone));
		cal.setTimeInMillis(millis);
		return cal.get(Calendar.YEAR) + "/" + cal.get(Calendar.MONTH) + "/" + cal.get(Calendar.DAY_OF_MONTH);
	}
	
	static boolean residence(String kind)
	{
		switch (kind)
		{
			case "hall":
				for (String zone : RESIDENCE_ZONES)
				{
					final java.util.List<String> inputs = new java.util.ArrayList<>(java.util.Arrays.asList(INPUTS));
					for (String day : CHANGE_DAYS)
						inputs.add(day + "T00:30:00.250");
					for (String local : inputs)
					{
						final long in = epoch(zone, local);
						for (int[] c : HALL)
							System.out.println("hall " + zone + " " + local + " " + c[0] + ";" + c[1] + ";" + c[2] + ";" + c[3] + ";" + c[4] + " => " + in + " " + hall(zone, in, c));
					}
				}
				return true;
			case "castlehour":
				for (String zone : RESIDENCE_ZONES)
					for (String day : CHANGE_DAYS)
					{
						final String local = day + "T18:00:00.000";
						final long in = epoch(zone, local);
						for (int hour : SIEGE_HOURS)
							System.out.println("castlehour " + zone + " " + local + " " + hour + " => " + in + " " + castleHour(zone, in, hour));
					}
				return true;
			case "festival":
				for (String zone : RESIDENCE_ZONES)
					for (String day : CHANGE_DAYS)
						for (String time : new String[] { "T00:00:00.000", "T00:30:00.000", "T12:00:00.000", "T23:59:59.999" })
						{
							final String local = day + time;
							final long in = epoch(zone, local);
							System.out.println("festival " + zone + " " + local + " => " + in + " " + festival(zone, in));
						}
				return true;
		}
		return false;
	}
	
	public static void main(String[] args)
	{
		final String kind = args[0];
		if (residence(kind))
			return;
		for (String zone : ZONES)
		{
			if (kind.equals("sevensigns"))
			{
				for (String local : sevenSignsInputs())
				{
					final long in = epoch(zone, local);
					System.out.println("sevensigns " + zone + " " + local + " => " + in + " " + sevenSigns(zone, in));
				}
				continue;
			}
			final java.util.List<String> inputs = new java.util.ArrayList<>(java.util.Arrays.asList(INPUTS));
			if (!kind.equals("manor"))
				inputs.addAll(java.util.Arrays.asList(WEEK_EDGES));
			for (String local : inputs)
			{
				final long in = epoch(zone, local);
				switch (kind)
				{
					case "lottery":
						System.out.println("lottery " + zone + " " + local + " => " + in + " " + lottery(zone, in));
						break;
					case "fishing":
						System.out.println("fishing " + zone + " " + local + " => " + in + " " + fishing(zone, in));
						break;
					case "siege":
						for (int castle : new int[] { 1, 3 })
							System.out.println("siege " + zone + " " + local + " " + castle + " => " + in + " " + siege(zone, in, castle));
						break;
					default:
						for (int[] c : MANOR)
							for (String mode : new String[]
							{
								"modifiable",
								"maintenance",
								"approved"
							})
								System.out.println("manor " + zone + " " + local + " " + mode + " " + c[0] + ":" + c[1] + "," + c[2] + ":" + c[3] + "+" + c[4] + " => " + in + " " + manor(zone, in, mode, c));
						break;
				}
			}
		}
	}
}
