package net.sf.l2j.gameserver.model.actor;

import net.sf.l2j.gameserver.enums.Paperdoll;

/** A player wearing every accessory. */
public class Player extends Creature
{
	public static final class Inventory
	{
		public boolean hasItemIn(Paperdoll slot)
		{
			return true;
		}
	}
	
	public Player(int attribute, double levelMod)
	{
		super(attribute, levelMod);
	}
	
	public Inventory getInventory()
	{
		return new Inventory();
	}
}
