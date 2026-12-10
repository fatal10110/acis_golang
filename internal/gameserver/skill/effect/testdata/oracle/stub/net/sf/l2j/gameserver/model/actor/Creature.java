package net.sf.l2j.gameserver.model.actor;

public class Creature
{
	/** One attribute stands for whichever a row's builtin reads. */
	public static final class Status
	{
		private final int _attribute;
		private final double _levelMod;
		
		Status(int attribute, double levelMod)
		{
			_attribute = attribute;
			_levelMod = levelMod;
		}
		
		public int getSTR()
		{
			return _attribute;
		}
		
		public int getINT()
		{
			return _attribute;
		}
		
		public int getMEN()
		{
			return _attribute;
		}
		
		public double getLevelMod()
		{
			return _levelMod;
		}
	}
	
	private final Status _status;
	
	public Creature(int attribute, double levelMod)
	{
		_status = new Status(attribute, levelMod);
	}
	
	public Status getStatus()
	{
		return _status;
	}
}
