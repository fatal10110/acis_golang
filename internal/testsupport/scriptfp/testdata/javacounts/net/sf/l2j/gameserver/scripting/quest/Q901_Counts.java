package net.sf.l2j.gameserver.scripting.quest;

import java.util.HashMap;
import java.util.Map;

import net.sf.l2j.gameserver.scripting.Quest;

/**
 * Fixture: the ids of a quest's drop table are written again elsewhere.
 */
public class Q901_Counts extends Quest
{
	// Only registrations use these.
	private static final int KEEPER = 30001;
	private static final int SCOUT = 20002;
	private static final int[] GUARDS =
	{
		20003,
		20004
	};
	
	private static final Map<Integer, Integer> CHANCES = new HashMap<>();
	
	public Q901_Counts()
	{
		super(901);
		CHANCES.put(20005, 500000);
		CHANCES.put(20006, 400000);
		addQuestStart(KEEPER);
		addTalkId(KEEPER);
		addAttacked(SCOUT);
		for (int id : GUARDS)
			addMyDying(id);
		addMyDying(20005, 20006);
	}
	
	void kill(int npcId)
	{
		if (npcId == 20005)
			spawn(20006);
	}
	
	private void spawn(int npcId)
	{
	}
}
