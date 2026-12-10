package net.sf.l2j.gameserver.skills.conditions;

import net.sf.l2j.gameserver.model.actor.Creature;
import net.sf.l2j.gameserver.skills.L2Skill;

public class Condition
{
	private final boolean _result;
	
	public Condition(boolean result)
	{
		_result = result;
	}
	
	public boolean test(Creature effector, Creature effected, L2Skill skill)
	{
		return _result;
	}
}
